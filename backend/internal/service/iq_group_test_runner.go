package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/robfig/cron/v3"
)

// 分组测智的后台运行：
//   - 到点触发计划：每分钟查一次 next_run_at 已到的计划（与账号测智相同的分钟级调度），
//     用条件更新抢占本次运行，多实例下只有一台执行；上一轮没结束就跳过本次。
//   - 查检测结果：manxue 不会主动通知完成，每个检测提交后起一个跟踪协程，每 5 秒查一次，
//     出结果或超时即结束；没有检测在跑时不发任何请求。
//   - 接管：跟踪协程每一步都会推进 next_poll_at；超过 90 秒没被推进的进行中记录
//     （实例崩溃 / 重启）会被某一台实例原子认领后继续跟踪。

const iqGroupLogTag = "service.iq_group_test"

// Start 启动分钟级调度，并接管重启前未完成的检测。
func (s *IQGroupTestService) Start() {
	if s == nil || s.repo == nil {
		return
	}
	s.startOnce.Do(func() {
		c := cron.New(cron.WithParser(scheduledTestCronParser), cron.WithLocation(s.loc))
		if _, err := c.AddFunc("* * * * *", s.tick); err != nil {
			logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] scheduler not started: %v", err)
			return
		}
		s.mu.Lock()
		s.cron = c
		s.mu.Unlock()
		c.Start()
		s.goBackground(func() {
			if !s.sleep(15 * time.Second) {
				return
			}
			ctx, cancel := context.WithTimeout(s.ctx, time.Minute)
			defer cancel()
			s.adoptStale(ctx)
		})
	})
}

// Stop 停止调度并等待跟踪协程退出（最多 5 秒）；未完成的检测会在重启后被接管。
func (s *IQGroupTestService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		s.mu.Lock()
		s.stopped = true
		c := s.cron
		s.mu.Unlock()
		if c != nil {
			stopCtx := c.Stop()
			select {
			case <-stopCtx.Done():
			case <-time.After(3 * time.Second):
			}
		}
		s.cancel()
		done := make(chan struct{})
		go func() {
			s.wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	})
}

func (s *IQGroupTestService) goBackground(fn func()) bool {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return false
	}
	s.wg.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.wg.Done()
		defer func() {
			if r := recover(); r != nil {
				logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] background panic: %v", r)
			}
		}()
		fn()
	}()
	return true
}

// sleep 等待 d；服务停止时返回 false。
func (s *IQGroupTestService) sleep(d time.Duration) bool {
	if d <= 0 {
		return s.ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-s.ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func (s *IQGroupTestService) tick() {
	ctx, cancel := context.WithTimeout(s.ctx, 50*time.Second)
	defer cancel()
	s.runDuePlans(ctx)
	s.adoptStale(ctx)
}

// runDuePlans 触发到点的计划。
func (s *IQGroupTestService) runDuePlans(ctx context.Context) {
	now := s.now()
	plans, err := s.repo.ListDueGroupPlans(ctx, now)
	if err != nil {
		logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] list due plans failed: %v", err)
		return
	}
	var offset time.Duration
	for _, p := range plans {
		next := s.nextRunFor(p)
		claimed, err := s.repo.ClaimGroupPlanRun(ctx, p.ID, p.NextRunAt, next, now)
		if err != nil || !claimed {
			continue
		}
		active, err := s.repo.HasActiveGroupRound(ctx, p.ID)
		if err != nil {
			continue
		}
		if active {
			logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] plan=%d previous round still running, skip", p.ID)
			continue
		}
		if _, err := s.startRound(ctx, p, offset); err != nil {
			logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] plan=%d start round failed: %v", p.ID, err)
			continue
		}
		offset += time.Duration(len(p.Benchmarks)) * iqGroupSubmitSpacing
	}
}

// startRound 为计划生成一轮检测记录（每个检测类型一条）并开始跟踪。
func (s *IQGroupTestService) startRound(ctx context.Context, p *IQGroupPlan, offset time.Duration) ([]*IQGroupResult, error) {
	now := s.now()
	roundID := newIQGroupRoundID(now)
	baseURL, baseErr := s.resolveTargetBaseURL(ctx, p.BaseURL)
	key, keyErr := s.apiKeyRepo.GetByID(ctx, p.APIKeyID)
	keyProblem := iqGroupKeyProblem(key, keyErr, p.GroupID)

	groupName := p.GroupName
	keyName := p.APIKeyName
	if key != nil {
		keyName = key.Name
		if key.Group != nil && key.Group.ID == p.GroupID && key.Group.Name != "" {
			groupName = key.Group.Name
		}
	}
	planID := p.ID
	results := make([]*IQGroupResult, 0, len(p.Benchmarks))
	for i, b := range p.Benchmarks {
		r := &IQGroupResult{
			PlanID:          &planID,
			RoundID:         roundID,
			GroupID:         p.GroupID,
			GroupName:       groupName,
			APIKeyID:        p.APIKeyID,
			APIKeyName:      keyName,
			BaseURL:         baseURL,
			Benchmark:       b,
			Model:           p.Model,
			ReasoningEffort: p.ReasoningEffort,
			ServiceTier:     p.ServiceTier,
			IdempotencyKey:  newIQGroupRandomHex(16),
			Status:          IQGroupStatusPending,
		}
		switch {
		case baseErr != nil:
			iqGroupMarkFinished(r, IQGroupStatusError, baseErr.Error(), now)
		case keyProblem != "":
			iqGroupMarkFinished(r, IQGroupStatusError, keyProblem, now)
		default:
			next := now.Add(offset + time.Duration(i)*iqGroupSubmitSpacing)
			r.NextPollAt = &next
		}
		results = append(results, r)
	}
	if err := s.repo.CreateGroupResults(ctx, results); err != nil {
		return nil, err
	}
	_ = s.repo.TouchGroupPlanRun(ctx, p.ID, now)

	pending := 0
	for _, r := range results {
		if r.Status == IQGroupStatusPending {
			pending++
			s.track(r.ID)
		}
	}
	if pending == 0 && len(results) > 0 {
		s.finalizeRound(ctx, results[0])
	}
	return results, nil
}

func iqGroupMarkFinished(r *IQGroupResult, status, msg string, now time.Time) {
	r.Status = status
	r.ErrorMessage = msg
	r.FinishedAt = &now
	r.NextPollAt = nil
}

// track 为一条记录起跟踪协程（同一实例内不重复）。
func (s *IQGroupTestService) track(id int64) {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	if _, ok := s.tracking[id]; ok {
		s.mu.Unlock()
		return
	}
	s.tracking[id] = struct{}{}
	s.wg.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.wg.Done()
		defer func() {
			s.mu.Lock()
			delete(s.tracking, id)
			s.mu.Unlock()
		}()
		defer func() {
			if r := recover(); r != nil {
				logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] result=%d tracker panic: %v", id, r)
			}
		}()
		s.trackLoop(id)
	}()
}

func (s *IQGroupTestService) trackLoop(id int64) {
	for s.ctx.Err() == nil {
		ctx, cancel := context.WithTimeout(s.ctx, iqGroupStepTimeout)
		r, err := s.repo.GetGroupResult(ctx, id, false)
		if err != nil {
			cancel()
			if errors.Is(err, ErrIQGroupResultNotFound) {
				return
			}
			if !s.sleep(10 * time.Second) {
				return
			}
			continue
		}
		if iqGroupTerminal(r.Status) {
			s.finalizeRound(ctx, r)
			cancel()
			return
		}
		if r.NextPollAt != nil {
			if wait := r.NextPollAt.Sub(s.now()); wait > 0 {
				cancel()
				if !s.sleep(wait) {
					return
				}
				continue
			}
		}
		s.step(ctx, r)
		cancel()
	}
}

// step 推进一次：提交或查询，并处理超时。
func (s *IQGroupTestService) step(ctx context.Context, r *IQGroupResult) {
	now := s.now()
	if r.Status == IQGroupStatusRunning && r.SubmittedAt != nil && now.Sub(*r.SubmittedAt) > iqGroupTaskTimeout {
		if client, err := s.manxueClient(ctx); err == nil && r.RemoteID != "" {
			_ = client.Cancel(ctx, r.RemoteID)
		}
		s.finish(ctx, r, IQGroupStatusError, "检测超时：提交后 15 分钟仍未完成")
		return
	}
	if r.Status == IQGroupStatusPending && now.Sub(r.CreatedAt) > iqGroupTaskTimeout {
		s.finish(ctx, r, IQGroupStatusError, "检测超时：15 分钟内未能提交到 manxue")
		return
	}
	client, err := s.manxueClient(ctx)
	if err != nil {
		s.finish(ctx, r, IQGroupStatusError, "manxue 设置无效："+err.Error())
		return
	}
	switch r.Status {
	case IQGroupStatusPending:
		s.submit(ctx, client, r)
	case IQGroupStatusRunning:
		s.poll(ctx, client, r)
	}
}

func (s *IQGroupTestService) finish(ctx context.Context, r *IQGroupResult, status, msg string) {
	iqGroupMarkFinished(r, status, msg, s.now())
	_, _ = s.repo.UpdateGroupResult(ctx, r)
}

func iqGroupRetryAfter(err error) time.Duration {
	var apiErr *IQManxueAPIError
	if errors.As(err, &apiErr) {
		return apiErr.RetryAfter
	}
	return 0
}

// iqGroupBackoff 计算提交失败后的等待时间：优先 Retry-After，否则 10s 起指数退避，最多 2 分钟。
func iqGroupBackoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > 10*time.Minute {
			return 10 * time.Minute
		}
		return retryAfter
	}
	d := 10 * time.Second
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= 2*time.Minute {
			return 2 * time.Minute
		}
	}
	return d
}

func (s *IQGroupTestService) submit(ctx context.Context, client *iqManxueClient, r *IQGroupResult) {
	key, keyErr := s.apiKeyRepo.GetByID(ctx, r.APIKeyID)
	if problem := iqGroupKeyProblem(key, keyErr, r.GroupID); problem != "" {
		s.finish(ctx, r, IQGroupStatusError, problem)
		return
	}
	if strings.TrimSpace(r.BaseURL) == "" {
		s.finish(ctx, r, IQGroupStatusError, "检测地址为空")
		return
	}
	task, err := client.Submit(ctx, IQManxueSubmitRequest{
		Benchmark:       r.Benchmark,
		BaseURL:         r.BaseURL,
		APIKey:          key.Key,
		Model:           r.Model,
		ReasoningEffort: r.ReasoningEffort,
		ServiceTier:     r.ServiceTier,
	}, r.IdempotencyKey)
	now := s.now()
	if err != nil {
		var apiErr *IQManxueAPIError
		if errors.As(err, &apiErr) && !apiErr.Retryable() {
			s.finish(ctx, r, IQGroupStatusError, "manxue 拒绝了检测请求："+apiErr.Error())
			return
		}
		r.Attempts++
		if r.Attempts >= iqGroupMaxSubmitAttempts {
			s.finish(ctx, r, IQGroupStatusError, "提交到 manxue 失败："+iqTruncate(err.Error(), 500))
			return
		}
		next := now.Add(iqGroupBackoff(r.Attempts, iqGroupRetryAfter(err)))
		r.NextPollAt = &next
		r.ErrorMessage = "提交失败，稍后重试：" + iqTruncate(err.Error(), 500)
		_, _ = s.repo.UpdateGroupResult(ctx, r)
		return
	}
	if task == nil || task.ID == "" {
		s.finish(ctx, r, IQGroupStatusError, "manxue 没有返回任务 id")
		return
	}
	r.RemoteID = task.ID
	r.Status = IQGroupStatusRunning
	r.Phase = task.Phase
	r.RemoteExpiresAt = task.ExpiresAt
	r.SubmittedAt = &now
	r.Attempts = 0
	r.ErrorMessage = ""
	next := now.Add(iqGroupPollInterval)
	r.NextPollAt = &next
	if task.Terminal() {
		applyIQManxueTask(r, task, now)
	}
	_, _ = s.repo.UpdateGroupResult(ctx, r)
}

func (s *IQGroupTestService) poll(ctx context.Context, client *iqManxueClient, r *IQGroupResult) {
	task, err := client.Get(ctx, r.RemoteID)
	now := s.now()
	if err != nil {
		if isIQManxueNotFound(err) {
			s.finish(ctx, r, IQGroupStatusExpired, "manxue 上的任务已不存在（服务重启或超过 1 小时保留期）")
			return
		}
		r.Attempts++
		delay := iqGroupPollInterval
		if ra := iqGroupRetryAfter(err); ra > delay {
			delay = ra
		} else if r.Attempts > 3 {
			delay = 15 * time.Second
		}
		next := now.Add(delay)
		r.NextPollAt = &next
		_, _ = s.repo.UpdateGroupResult(ctx, r)
		return
	}
	r.Attempts = 0
	if task.Phase != "" {
		r.Phase = task.Phase
	}
	if task.ExpiresAt != nil {
		r.RemoteExpiresAt = task.ExpiresAt
	}
	if task.Terminal() {
		applyIQManxueTask(r, task, now)
	} else {
		next := now.Add(iqGroupPollInterval)
		r.NextPollAt = &next
	}
	_, _ = s.repo.UpdateGroupResult(ctx, r)
}

// applyIQManxueTask 把终态任务写进记录。
func applyIQManxueTask(r *IQGroupResult, t *IQManxueTask, now time.Time) {
	r.Status = t.Status
	r.Quality = normalizeIQGroupQuality(t.Assessment.Quality)
	if r.Status == IQGroupStatusSucceeded && r.Quality == "" {
		r.Quality = IQGroupQualityUnknown
	}
	r.Label = iqTruncate(t.Assessment.Label, 64)
	r.Reason = t.Assessment.Reason
	r.AssessmentSource = iqTruncate(t.Assessment.Source, 255)
	if t.Prompt != "" {
		r.Prompt = t.Prompt
	}
	r.InputTokens = t.InputTokens
	r.OutputTokens = t.OutputTokens
	r.DurationMs = t.DurationMs
	r.HTML = t.HTML
	r.HasHTML = t.HTML != ""
	if len(t.Raw) > 0 {
		r.RawResult = t.Raw
	}
	r.ErrorMessage = iqTruncate(t.Error, 2000)
	if t.HTMLTooLarge {
		if r.ErrorMessage != "" {
			r.ErrorMessage += "；"
		}
		r.ErrorMessage += "作品源码超过 4 MiB，未保存"
	}
	r.FinishedAt = &now
	r.NextPollAt = nil
}

// finalizeRound 一轮全部结束后汇总判定、写回计划，并清理超出保留轮数的旧记录。
func (s *IQGroupTestService) finalizeRound(ctx context.Context, r *IQGroupResult) {
	if r == nil || r.PlanID == nil {
		return
	}
	results, err := s.repo.ListRoundResults(ctx, r.RoundID)
	if err != nil || len(results) == 0 {
		return
	}
	startedAt := results[0].CreatedAt
	for _, x := range results {
		if !iqGroupTerminal(x.Status) {
			return
		}
		if x.CreatedAt.Before(startedAt) {
			startedAt = x.CreatedAt
		}
	}
	verdict := AggregateIQGroupVerdict(results)
	if err := s.repo.UpdateGroupPlanVerdict(ctx, *r.PlanID, r.RoundID, verdict, startedAt); err != nil {
		logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] plan=%d update verdict failed: %v", *r.PlanID, err)
		return
	}
	if p, err := s.repo.GetGroupPlan(ctx, *r.PlanID); err == nil && p.MaxRounds > 0 {
		_ = s.repo.PruneGroupRounds(ctx, p.ID, p.MaxRounds)
	}
}

// adoptStale 认领长时间没被推进的进行中记录并继续跟踪。
func (s *IQGroupTestService) adoptStale(ctx context.Context) {
	now := s.now()
	ids, err := s.repo.ClaimStaleGroupResults(ctx, now.Add(-iqGroupStaleAfter), now, iqGroupAdoptBatch)
	if err != nil {
		logger.LegacyPrintf(iqGroupLogTag, "[IQGroupTest] adopt stale results failed: %v", err)
		return
	}
	for _, id := range ids {
		s.track(id)
	}
}
