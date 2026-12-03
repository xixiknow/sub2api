//go:build unit

package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

// ---------------- fakes ----------------

type fakeIQGroupRepo struct {
	mu        sync.Mutex
	clock     func() time.Time
	plans     map[int64]*IQGroupPlan
	results   map[int64]*IQGroupResult
	html      map[int64]string
	nextPlan  int64
	nextRes   int64
	resultSeq map[int64]int
}

func newFakeIQGroupRepo(clock func() time.Time) *fakeIQGroupRepo {
	return &fakeIQGroupRepo{clock: clock, plans: map[int64]*IQGroupPlan{}, results: map[int64]*IQGroupResult{}, html: map[int64]string{}, resultSeq: map[int64]int{}}
}

func clonePlan(p *IQGroupPlan) *IQGroupPlan {
	cp := *p
	cp.Benchmarks = append([]string{}, p.Benchmarks...)
	return &cp
}

func (f *fakeIQGroupRepo) cloneResult(r *IQGroupResult, withHTML bool) *IQGroupResult {
	cp := *r
	cp.HTML = ""
	cp.HasHTML = f.html[r.ID] != ""
	if withHTML {
		cp.HTML = f.html[r.ID]
	}
	return &cp
}

func (f *fakeIQGroupRepo) CreateGroupPlan(_ context.Context, p *IQGroupPlan) (*IQGroupPlan, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.plans {
		if x.GroupID == p.GroupID {
			return nil, infraerrors.Conflict("IQ_GROUP_PLAN_EXISTS", "exists")
		}
	}
	f.nextPlan++
	cp := clonePlan(p)
	cp.ID = f.nextPlan
	cp.CreatedAt, cp.UpdatedAt = f.clock(), f.clock()
	f.plans[cp.ID] = cp
	return clonePlan(cp), nil
}

func (f *fakeIQGroupRepo) UpdateGroupPlan(_ context.Context, p *IQGroupPlan) (*IQGroupPlan, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.plans[p.ID]; !ok {
		return nil, ErrIQGroupPlanNotFound
	}
	f.plans[p.ID] = clonePlan(p)
	return clonePlan(p), nil
}

func (f *fakeIQGroupRepo) GetGroupPlan(_ context.Context, id int64) (*IQGroupPlan, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.plans[id]
	if !ok {
		return nil, ErrIQGroupPlanNotFound
	}
	return clonePlan(p), nil
}

func (f *fakeIQGroupRepo) GetGroupPlanByGroup(_ context.Context, groupID int64) (*IQGroupPlan, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.plans {
		if p.GroupID == groupID {
			return clonePlan(p), nil
		}
	}
	return nil, ErrIQGroupPlanNotFound
}

func (f *fakeIQGroupRepo) DeleteGroupPlan(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.plans, id)
	for _, r := range f.results {
		if r.PlanID != nil && *r.PlanID == id {
			r.PlanID = nil
		}
	}
	return nil
}

func (f *fakeIQGroupRepo) listPlans(pred func(*IQGroupPlan) bool) []*IQGroupPlan {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*IQGroupPlan{}
	for _, p := range f.plans {
		if pred(p) {
			out = append(out, clonePlan(p))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (f *fakeIQGroupRepo) ListGroupPlans(context.Context) ([]*IQGroupPlan, error) {
	return f.listPlans(func(*IQGroupPlan) bool { return true }), nil
}

func (f *fakeIQGroupRepo) ListPublicGroupPlans(context.Context) ([]*IQGroupPlan, error) {
	return f.listPlans(func(p *IQGroupPlan) bool { return p.Enabled && p.Public }), nil
}

func (f *fakeIQGroupRepo) ListDueGroupPlans(_ context.Context, now time.Time) ([]*IQGroupPlan, error) {
	return f.listPlans(func(p *IQGroupPlan) bool {
		return p.Enabled && p.CronExpression != "" && p.NextRunAt != nil && !p.NextRunAt.After(now)
	}), nil
}

func (f *fakeIQGroupRepo) ClaimGroupPlanRun(_ context.Context, id int64, expected *time.Time, next *time.Time, now time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.plans[id]
	if !ok || !p.Enabled {
		return false, nil
	}
	same := (p.NextRunAt == nil && expected == nil) || (p.NextRunAt != nil && expected != nil && p.NextRunAt.Equal(*expected))
	if !same {
		return false, nil
	}
	p.NextRunAt = next
	p.LastRunAt = &now
	return true, nil
}

func (f *fakeIQGroupRepo) TouchGroupPlanRun(_ context.Context, id int64, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.plans[id]; ok {
		p.LastRunAt = &now
	}
	return nil
}

func (f *fakeIQGroupRepo) UpdateGroupPlanVerdict(_ context.Context, id int64, roundID, verdict string, testedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.plans[id]
	if !ok {
		return nil
	}
	if p.LastTestedAt == nil || !p.LastTestedAt.After(testedAt) {
		p.LastVerdict, p.LastRoundID = verdict, roundID
		t := testedAt
		p.LastTestedAt = &t
	}
	return nil
}

func (f *fakeIQGroupRepo) CreateGroupResults(_ context.Context, rs []*IQGroupResult) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range rs {
		f.nextRes++
		r.ID = f.nextRes
		r.CreatedAt, r.UpdatedAt = f.clock(), f.clock()
		cp := *r
		f.results[r.ID] = &cp
		f.resultSeq[r.ID] = int(f.nextRes)
	}
	return nil
}

func (f *fakeIQGroupRepo) GetGroupResult(_ context.Context, id int64, withHTML bool) (*IQGroupResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.results[id]
	if !ok {
		return nil, ErrIQGroupResultNotFound
	}
	return f.cloneResult(r, withHTML), nil
}

func (f *fakeIQGroupRepo) GetGroupResultHTML(_ context.Context, id int64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.results[id]; !ok {
		return "", ErrIQGroupResultNotFound
	}
	return f.html[id], nil
}

func (f *fakeIQGroupRepo) ListGroupResults(_ context.Context, fl IQGroupResultFilter) ([]*IQGroupResult, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	matched := []*IQGroupResult{}
	for _, r := range f.results {
		if fl.GroupID > 0 && r.GroupID != fl.GroupID {
			continue
		}
		if fl.Status != "" && r.Status != fl.Status {
			continue
		}
		if fl.Benchmark != "" && r.Benchmark != fl.Benchmark {
			continue
		}
		if fl.HasHTML && f.html[r.ID] == "" {
			continue
		}
		if fl.GroupIDs != nil {
			found := false
			for _, g := range fl.GroupIDs {
				if g == r.GroupID {
					found = true
				}
			}
			if !found {
				continue
			}
		}
		if fl.PublicOnly {
			if r.PlanID == nil {
				continue
			}
			p, ok := f.plans[*r.PlanID]
			if !ok || !p.Enabled || !p.Public || p.GroupID != r.GroupID {
				continue
			}
		}
		matched = append(matched, f.cloneResult(r, false))
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID > matched[j].ID })
	total := int64(len(matched))
	start := (fl.Page - 1) * fl.PageSize
	if start > len(matched) {
		start = len(matched)
	}
	end := start + fl.PageSize
	if end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

func (f *fakeIQGroupRepo) ListRoundResults(_ context.Context, roundID string) ([]*IQGroupResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*IQGroupResult{}
	for _, r := range f.results {
		if r.RoundID == roundID {
			out = append(out, f.cloneResult(r, false))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (f *fakeIQGroupRepo) UpdateGroupResult(_ context.Context, x *IQGroupResult) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.results[x.ID]
	if !ok || iqGroupTerminal(cur.Status) {
		return false, nil
	}
	cp := *x
	cp.HTML = ""
	cp.CreatedAt = cur.CreatedAt
	cp.UpdatedAt = f.clock()
	f.results[x.ID] = &cp
	if x.HTML != "" {
		f.html[x.ID] = x.HTML
	}
	return true, nil
}

func (f *fakeIQGroupRepo) DeleteGroupResult(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.results, id)
	delete(f.html, id)
	return nil
}

func (f *fakeIQGroupRepo) HasActiveGroupRound(_ context.Context, planID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.results {
		if r.PlanID != nil && *r.PlanID == planID && !iqGroupTerminal(r.Status) {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeIQGroupRepo) ClaimStaleGroupResults(_ context.Context, staleBefore, now time.Time, limit int) ([]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := []int64{}
	for id, r := range f.results {
		if iqGroupTerminal(r.Status) {
			continue
		}
		if r.NextPollAt == nil || r.NextPollAt.Before(staleBefore) {
			n := now
			r.NextPollAt = &n
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if len(ids) > limit {
		ids = ids[:limit]
	}
	return ids, nil
}

func (f *fakeIQGroupRepo) PruneGroupRounds(_ context.Context, planID int64, keep int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	latest := map[string]int64{}
	for _, r := range f.results {
		if r.PlanID != nil && *r.PlanID == planID && r.ID > latest[r.RoundID] {
			latest[r.RoundID] = r.ID
		}
	}
	rounds := make([]string, 0, len(latest))
	for k := range latest {
		rounds = append(rounds, k)
	}
	sort.Slice(rounds, func(i, j int) bool { return latest[rounds[i]] > latest[rounds[j]] })
	if len(rounds) <= keep {
		return nil
	}
	drop := map[string]bool{}
	for _, rd := range rounds[keep:] {
		drop[rd] = true
	}
	for id, r := range f.results {
		if drop[r.RoundID] && iqGroupTerminal(r.Status) {
			delete(f.results, id)
			delete(f.html, id)
		}
	}
	return nil
}

func (f *fakeIQGroupRepo) CountGroupArtworks(_ context.Context, groupIDs []int64) (map[int64]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[int64]int64{}
	for _, r := range f.results {
		if r.Status == IQGroupStatusSucceeded && f.html[r.ID] != "" {
			for _, g := range groupIDs {
				if g == r.GroupID {
					out[g]++
				}
			}
		}
	}
	return out, nil
}

type fakeIQKeyRepo struct {
	APIKeyRepository
	keys map[int64]*APIKey
}

func (f *fakeIQKeyRepo) GetByID(_ context.Context, id int64) (*APIKey, error) {
	k, ok := f.keys[id]
	if !ok {
		return nil, ErrAPIKeyNotFound
	}
	cp := *k
	return &cp, nil
}

func (f *fakeIQKeyRepo) VerifyOwnership(_ context.Context, userID int64, ids []int64) ([]int64, error) {
	out := []int64{}
	for _, id := range ids {
		if k, ok := f.keys[id]; ok && k.UserID == userID {
			out = append(out, id)
		}
	}
	return out, nil
}

func (f *fakeIQKeyRepo) ListByUserID(_ context.Context, userID int64, _ pagination.PaginationParams, _ APIKeyListFilters) ([]APIKey, *pagination.PaginationResult, error) {
	out := []APIKey{}
	for _, k := range f.keys {
		if k.UserID == userID {
			out = append(out, *k)
		}
	}
	return out, nil, nil
}

type fakeIQSettingRepo struct {
	SettingRepository
	mu sync.Mutex
	v  map[string]string
}

func (f *fakeIQSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]string{}
	for _, k := range keys {
		if v, ok := f.v[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (f *fakeIQSettingRepo) SetMultiple(_ context.Context, m map[string]string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for k, v := range m {
		f.v[k] = v
	}
	return nil
}

type fakeIQEncryptor struct{}

func (fakeIQEncryptor) Encrypt(p string) (string, error) {
	return "enc:" + base64.StdEncoding.EncodeToString([]byte(p)), nil
}

func (fakeIQEncryptor) Decrypt(c string) (string, error) {
	raw, ok := strings.CutPrefix(c, "enc:")
	if !ok {
		return "", errors.New("bad ciphertext")
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	return string(b), err
}

// fakeManxue 模拟 manxue：POST 建任务；GET 依次返回 running → 终态。
type fakeManxue struct {
	mu          sync.Mutex
	submitCode  int
	retryAfter  string
	created     map[string]string // remote id → benchmark
	polls       map[string]int
	quality     map[string]string // benchmark → quality
	notFound    bool
	lastBody    map[string]any
	lastIdemKey string
}

func (m *fakeManxue) handler(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/tests":
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &m.lastBody)
		m.lastIdemKey = r.Header.Get("Idempotency-Key")
		if m.submitCode != 0 && m.submitCode != http.StatusAccepted {
			if m.retryAfter != "" {
				w.Header().Set("Retry-After", m.retryAfter)
			}
			w.WriteHeader(m.submitCode)
			_, _ = w.Write([]byte(`{"error":"rejected by fake"}`))
			return
		}
		bench, _ := m.lastBody["benchmark"].(string)
		id := "task-" + bench
		m.created[id] = bench
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"id":"` + id + `","benchmark":"` + bench + `","status":"running","phase":"generating","expires_at":"2026-11-25T13:00:00Z"}`))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/tests/"):
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/tests/")
		bench, ok := m.created[id]
		if !ok || m.notFound {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
			return
		}
		m.polls[id]++
		if m.polls[id] < 2 {
			_, _ = w.Write([]byte(`{"id":"` + id + `","status":"running","phase":"classifying"}`))
			return
		}
		q := m.quality[bench]
		if q == "" {
			q = "normal"
		}
		resp := map[string]any{
			"id": id, "benchmark": bench, "status": "succeeded", "phase": "complete",
			"assessment": map[string]any{"quality": q, "label": "正常", "reason": "ok", "source": "source_classifier:test"},
			"result":     map[string]any{"html": "<html><body>" + bench + "</body></html>", "prompt": "draw " + bench, "input_tokens": 20306, "output_tokens": 3989, "duration_ms": 61776},
		}
		b, _ := json.Marshal(resp)
		_, _ = w.Write(b)
	case r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

type iqGroupFixture struct {
	svc      *IQGroupTestService
	repo     *fakeIQGroupRepo
	keys     *fakeIQKeyRepo
	manxue   *fakeManxue
	server   *httptest.Server
	now      time.Time
	settings *fakeIQSettingRepo
}

func newIQGroupFixture(t *testing.T) *iqGroupFixture {
	t.Helper()
	fx := &iqGroupFixture{now: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return fx.now }
	fx.repo = newFakeIQGroupRepo(clock)
	g1, g2 := int64(1), int64(2)
	fx.keys = &fakeIQKeyRepo{keys: map[int64]*APIKey{
		11: {ID: 11, UserID: 7, Key: "sk-group-one-secret", Name: "key-one", GroupID: &g1, Status: StatusActive, Group: &Group{ID: 1, Name: "GPT 稳定", Platform: "openai"}},
		12: {ID: 12, UserID: 7, Key: "sk-group-two-secret", Name: "key-two", GroupID: &g2, Status: StatusActive, Group: &Group{ID: 2, Name: "GPT 特惠", Platform: "openai"}},
		13: {ID: 13, UserID: 7, Key: "sk-group-one-other", Name: "key-one-b", GroupID: &g1, Status: StatusActive, Group: &Group{ID: 1, Name: "GPT 稳定", Platform: "openai"}},
		99: {ID: 99, UserID: 8, Key: "sk-someone-else", Name: "not-mine", GroupID: &g2, Status: StatusActive},
	}}
	fx.manxue = &fakeManxue{created: map[string]string{}, polls: map[string]int{}, quality: map[string]string{}}
	fx.server = httptest.NewServer(http.HandlerFunc(fx.manxue.handler))
	t.Cleanup(fx.server.Close)
	fx.settings = &fakeIQSettingRepo{v: map[string]string{
		SettingKeyIQManxueBaseURL: fx.server.URL,
		SettingKeyAPIBaseURL:      "https://api.example.com",
	}}
	fx.svc = NewIQGroupTestService(fx.repo, fx.keys, nil, fx.settings, nil, fakeIQEncryptor{}, nil)
	fx.svc.loc = time.UTC
	fx.svc.now = clock
	fx.svc.httpClientFor = func(string) (*http.Client, error) { return fx.server.Client(), nil }
	// 测试里手动推进每一步，不起后台跟踪协程。
	fx.svc.stopped = true
	return fx
}

func (fx *iqGroupFixture) createPlan(t *testing.T, keyID int64, benchmarks ...string) *IQGroupPlan {
	t.Helper()
	plans, err := fx.svc.CreateGroupPlans(context.Background(), 7, IQGroupPlanInput{
		APIKeyIDs: []int64{keyID}, Benchmarks: benchmarks, CronExpression: "*/10 * * * *",
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	return plans[0]
}

// ---------------- tests ----------------

func TestIQManxueClientSubmitAndRetryAfter(t *testing.T) {
	fx := newIQGroupFixture(t)
	client := newIQManxueClient(fx.server.URL, fx.server.Client())
	task, err := client.Submit(context.Background(), IQManxueSubmitRequest{Benchmark: "pelican", BaseURL: "https://api.example.com/v1", APIKey: "sk-x", Model: "gpt-6-astra"}, "idem-1")
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if task.ID != "task-pelican" || task.Status != "running" || task.Phase != "generating" || task.ExpiresAt == nil {
		t.Fatalf("unexpected task: %+v", task)
	}
	if fx.manxue.lastIdemKey != "idem-1" || fx.manxue.lastBody["api_key"] != "sk-x" || fx.manxue.lastBody["base_url"] != "https://api.example.com/v1" {
		t.Fatalf("unexpected request: key=%q body=%v", fx.manxue.lastIdemKey, fx.manxue.lastBody)
	}
	if _, ok := fx.manxue.lastBody["service_tier"]; ok {
		t.Fatalf("empty service_tier should be omitted")
	}

	fx.manxue.submitCode, fx.manxue.retryAfter = http.StatusTooManyRequests, "7"
	_, err = client.Submit(context.Background(), IQManxueSubmitRequest{Benchmark: "pelican"}, "")
	var apiErr *IQManxueAPIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.RetryAfter != 7*time.Second || !apiErr.Retryable() || !strings.Contains(apiErr.Message, "rejected") {
		t.Fatalf("unexpected error: %#v", err)
	}
}

func TestParseIQManxueTaskStripsHTMLFromRaw(t *testing.T) {
	raw := []byte(`{"id":"t1","status":"succeeded","phase":"complete","assessment":{"quality":"Degraded","label":"疑似降智","reason":"r","source":"s"},"result":{"html":"<html>x</html>","prompt":"p","input_tokens":12,"output_tokens":34,"duration_ms":56}}`)
	task, err := parseIQManxueTask(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !task.Terminal() || task.Assessment.Quality != "degraded" || task.HTML != "<html>x</html>" || task.Prompt != "p" || task.InputTokens != 12 || task.OutputTokens != 34 || task.DurationMs != 56 {
		t.Fatalf("unexpected parse: %+v", task)
	}
	if strings.Contains(string(task.Raw), "<html>") || !strings.Contains(string(task.Raw), `"has_html":true`) {
		t.Fatalf("raw should drop html: %s", task.Raw)
	}

	big := `{"id":"t2","status":"succeeded","result":{"html":"` + strings.Repeat("a", iqManxueMaxHTMLBytes+1) + `"}}`
	task, err = parseIQManxueTask([]byte(big))
	if err != nil || !task.HTMLTooLarge || task.HTML != "" {
		t.Fatalf("expected oversize html to be dropped: err=%v tooLarge=%v", err, task.HTMLTooLarge)
	}
}

func TestNormalizeIQGatewayBaseURL(t *testing.T) {
	ok := map[string]string{
		"https://api.example.com":              "https://api.example.com/v1",
		"https://api.example.com/":             "https://api.example.com/v1",
		"https://api.example.com/v1/":          "https://api.example.com/v1",
		"https://api.example.com/v1/responses": "https://api.example.com/v1",
		"https://api.example.com/relay":        "https://api.example.com/relay/v1",
		" https://u:p@api.example.com/v1?x=1 ": "https://api.example.com/v1",
	}
	for in, want := range ok {
		got, err := normalizeIQGatewayBaseURL(in)
		if err != nil || got != want {
			t.Fatalf("normalize(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "http://api.example.com", "https://localhost:8080", "https://127.0.0.1", "https://192.168.1.2/v1", "https://10.0.0.1", "not a url"} {
		if _, err := normalizeIQGatewayBaseURL(bad); err == nil {
			t.Fatalf("normalize(%q) should fail", bad)
		}
	}
	if got, _ := normalizeIQManxueBaseURL(""); got != IQManxueDefaultBaseURL {
		t.Fatalf("default manxue url = %q", got)
	}
	if got, _ := normalizeIQManxueBaseURL("https://manxue.ai/api/"); got != "https://manxue.ai" {
		t.Fatalf("manxue url = %q", got)
	}
	if _, err := normalizeIQManxueBaseURL("ftp://manxue.ai"); err == nil {
		t.Fatal("ftp manxue url should fail")
	}
}

func TestAggregateIQGroupVerdict(t *testing.T) {
	r := func(status, quality string) *IQGroupResult { return &IQGroupResult{Status: status, Quality: quality} }
	cases := []struct {
		in   []*IQGroupResult
		want string
	}{
		{nil, IQGroupVerdictUnknown},
		{[]*IQGroupResult{r("succeeded", "normal"), r("succeeded", "normal")}, IQGroupVerdictPassed},
		{[]*IQGroupResult{r("succeeded", "normal"), r("succeeded", "degraded")}, IQGroupVerdictFailed},
		{[]*IQGroupResult{r("succeeded", "suspicious")}, IQGroupVerdictFailed},
		{[]*IQGroupResult{r("succeeded", "normal"), r("error", "")}, IQGroupVerdictUnknown},
		{[]*IQGroupResult{r("succeeded", "unknown")}, IQGroupVerdictUnknown},
		{[]*IQGroupResult{r("expired", ""), r("succeeded", "degraded")}, IQGroupVerdictFailed},
	}
	for i, c := range cases {
		if got := AggregateIQGroupVerdict(c.in); got != c.want {
			t.Fatalf("case %d: got %s want %s", i, got, c.want)
		}
	}
}

func TestValidateIQGroupCronAndRunsPerDay(t *testing.T) {
	from := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	for _, expr := range []string{"*/10 * * * *", "0 */6 * * *", "*/5 * * * *", "30 3 * * *"} {
		if err := validateIQGroupCron(expr, from); err != nil {
			t.Fatalf("%q should be valid: %v", expr, err)
		}
	}
	for _, expr := range []string{"* * * * *", "*/3 * * * *", "0,1 * * * *", "not cron"} {
		if err := validateIQGroupCron(expr, from); err == nil {
			t.Fatalf("%q should be rejected", expr)
		}
	}
	if n := iqGroupRunsPerDay("*/10 * * * *", from); n != 144 {
		t.Fatalf("runs per day = %d, want 144", n)
	}
	if n := iqGroupRunsPerDay("", from); n != 0 {
		t.Fatalf("manual plan runs per day = %d", n)
	}
}

func TestIQArtworkPreviewToken(t *testing.T) {
	fx := newIQGroupFixture(t)
	token, _, err := fx.svc.CreateArtworkPreviewToken(42, IQArtworkPreviewTTL)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := fx.svc.ResolveArtworkPreviewToken(token); err != nil || id != 42 {
		t.Fatalf("resolve = %d, %v", id, err)
	}
	fx.now = fx.now.Add(31 * time.Minute)
	if _, err := fx.svc.ResolveArtworkPreviewToken(token); !errors.Is(err, ErrIQArtworkTokenInvalid) {
		t.Fatalf("expired token should be invalid, got %v", err)
	}
	other, _ := fakeIQEncryptor{}.Encrypt(`{"v":1,"rid":42,"exp":9999999999}`)
	if _, err := fx.svc.ResolveArtworkPreviewToken(base64.RawURLEncoding.EncodeToString([]byte(other))); !errors.Is(err, ErrIQArtworkTokenInvalid) {
		t.Fatalf("token without purpose prefix should be invalid, got %v", err)
	}
	if _, err := fx.svc.ResolveArtworkPreviewToken("!!garbage!!"); !errors.Is(err, ErrIQArtworkTokenInvalid) {
		t.Fatalf("garbage token should be invalid, got %v", err)
	}
}

func TestIQGroupRoundLifecycle(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	plan := fx.createPlan(t, 11, "creative", "pelican")
	if strings.Join(plan.Benchmarks, ",") != "pelican,creative" || plan.Model != IQGroupDefaultModel || !plan.Enabled || !plan.Public || plan.RunsPerDay != 144 {
		t.Fatalf("unexpected plan defaults: %+v", plan)
	}
	fx.manxue.quality["creative"] = "degraded"

	results, err := fx.svc.RunGroupPlanNow(ctx, plan.ID)
	if err != nil || len(results) != 2 {
		t.Fatalf("run now: %v (%d results)", err, len(results))
	}
	if results[0].BaseURL != "https://api.example.com/v1" || results[0].GroupName != "GPT 稳定" || results[0].Status != IQGroupStatusPending {
		t.Fatalf("unexpected pending result: %+v", results[0])
	}
	if _, err := fx.svc.RunGroupPlanNow(ctx, plan.ID); err == nil {
		t.Fatal("second run while previous round is active should be rejected")
	}

	drive := func(id int64) *IQGroupResult {
		for i := 0; i < 5; i++ {
			r, err := fx.repo.GetGroupResult(ctx, id, false)
			if err != nil {
				t.Fatal(err)
			}
			if iqGroupTerminal(r.Status) {
				fx.svc.finalizeRound(ctx, r)
				return r
			}
			fx.svc.step(ctx, r)
			fx.now = fx.now.Add(6 * time.Second)
		}
		t.Fatalf("result %d did not finish", id)
		return nil
	}
	pelican := drive(results[0].ID)
	if fx.manxue.lastBody["api_key"] != "sk-group-one-secret" {
		t.Fatalf("manxue should receive the plan's key, got %v", fx.manxue.lastBody["api_key"])
	}
	if pelican.Status != IQGroupStatusSucceeded || pelican.Quality != IQGroupQualityNormal || !pelican.HasHTML || pelican.InputTokens != 20306 || pelican.Prompt != "draw pelican" {
		t.Fatalf("unexpected pelican result: %+v", pelican)
	}
	if p, _ := fx.repo.GetGroupPlan(ctx, plan.ID); p.LastVerdict != "" {
		t.Fatalf("verdict must wait for the whole round, got %q", p.LastVerdict)
	}
	creative := drive(results[1].ID)
	if creative.Quality != IQGroupQualityDegraded {
		t.Fatalf("unexpected creative result: %+v", creative)
	}
	p, _ := fx.repo.GetGroupPlan(ctx, plan.ID)
	if p.LastVerdict != IQGroupVerdictFailed || p.LastRoundID != results[0].RoundID {
		t.Fatalf("plan verdict = %q round=%q", p.LastVerdict, p.LastRoundID)
	}
	detail, err := fx.svc.GetGroupResult(ctx, pelican.ID)
	if err != nil || detail.HTML == "" || !strings.HasPrefix(detail.PreviewURL, IQArtworkPreviewPath) {
		t.Fatalf("detail should carry html and preview url: %+v %v", detail, err)
	}
	html, err := fx.svc.ArtworkHTMLByToken(ctx, strings.TrimPrefix(detail.PreviewURL, IQArtworkPreviewPath))
	if err != nil || !strings.Contains(html, "pelican") {
		t.Fatalf("preview html = %q, %v", html, err)
	}
}

func TestIQGroupSubmitErrorsAndExpiry(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	plan := fx.createPlan(t, 11, "pelican")

	// 429：留在 pending，按 Retry-After 推迟。
	fx.manxue.submitCode, fx.manxue.retryAfter = http.StatusTooManyRequests, "30"
	results, _ := fx.svc.RunGroupPlanNow(ctx, plan.ID)
	r, _ := fx.repo.GetGroupResult(ctx, results[0].ID, false)
	fx.svc.step(ctx, r)
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	if r.Status != IQGroupStatusPending || r.Attempts != 1 || r.NextPollAt == nil || r.NextPollAt.Sub(fx.now) != 30*time.Second {
		t.Fatalf("429 should back off: %+v", r)
	}

	// 400：不可重试，直接 error，并且一轮结束后判定为未知。
	fx.manxue.submitCode, fx.manxue.retryAfter = http.StatusBadRequest, ""
	fx.svc.step(ctx, r)
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	if r.Status != IQGroupStatusError || !strings.Contains(r.ErrorMessage, "拒绝") {
		t.Fatalf("400 should fail: %+v", r)
	}
	fx.svc.finalizeRound(ctx, r)
	if p, _ := fx.repo.GetGroupPlan(ctx, plan.ID); p.LastVerdict != IQGroupVerdictUnknown {
		t.Fatalf("verdict after error = %q", p.LastVerdict)
	}

	// 404：远端任务丢失 → expired。
	fx.manxue.submitCode = 0
	fx.now = fx.now.Add(time.Minute)
	results, _ = fx.svc.RunGroupPlanNow(ctx, plan.ID)
	r, _ = fx.repo.GetGroupResult(ctx, results[0].ID, false)
	fx.svc.step(ctx, r) // submit
	fx.manxue.notFound = true
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	fx.svc.step(ctx, r) // poll
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	if r.Status != IQGroupStatusExpired {
		t.Fatalf("404 should expire: %+v", r)
	}

	// 超时：提交 15 分钟后仍未完成 → error。
	fx.manxue.notFound = false
	fx.now = fx.now.Add(time.Minute)
	results, _ = fx.svc.RunGroupPlanNow(ctx, plan.ID)
	r, _ = fx.repo.GetGroupResult(ctx, results[0].ID, false)
	fx.svc.step(ctx, r)
	fx.now = fx.now.Add(16 * time.Minute)
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	fx.svc.step(ctx, r)
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	if r.Status != IQGroupStatusError || !strings.Contains(r.ErrorMessage, "超时") {
		t.Fatalf("stuck task should time out: %+v", r)
	}
}

func TestIQGroupKeyProblemMarksRoundError(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	plan := fx.createPlan(t, 11, "pelican")
	fx.keys.keys[11].Status = "disabled"
	results, err := fx.svc.RunGroupPlanNow(ctx, plan.ID)
	if err != nil || results[0].Status != IQGroupStatusError || !strings.Contains(results[0].ErrorMessage, "停用") {
		t.Fatalf("disabled key should produce an error result: %+v %v", results, err)
	}
	if p, _ := fx.repo.GetGroupPlan(ctx, plan.ID); p.LastVerdict != IQGroupVerdictUnknown {
		t.Fatalf("verdict = %q", p.LastVerdict)
	}
	// 基础地址缺失 / 非 https 时同样直接 error。
	fx.keys.keys[11].Status = StatusActive
	fx.settings.v[SettingKeyAPIBaseURL] = "http://insecure.example.com"
	results, _ = fx.svc.RunGroupPlanNow(ctx, plan.ID)
	if results[0].Status != IQGroupStatusError || !strings.Contains(results[0].ErrorMessage, "https") {
		t.Fatalf("http base url should be rejected: %+v", results[0])
	}
}

func TestIQGroupScheduledRunSkipsWhileActive(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	plan := fx.createPlan(t, 11, "pelican")
	if plan.NextRunAt == nil || !plan.NextRunAt.Equal(time.Date(2026, 11, 25, 12, 10, 0, 0, time.UTC)) {
		t.Fatalf("next run = %v", plan.NextRunAt)
	}
	fx.now = *plan.NextRunAt
	fx.svc.runDuePlans(ctx)
	active, _ := fx.repo.HasActiveGroupRound(ctx, plan.ID)
	if !active {
		t.Fatal("due plan should start a round")
	}
	p, _ := fx.repo.GetGroupPlan(ctx, plan.ID)
	if p.NextRunAt == nil || !p.NextRunAt.Equal(time.Date(2026, 11, 25, 12, 20, 0, 0, time.UTC)) {
		t.Fatalf("next run should advance, got %v", p.NextRunAt)
	}
	fx.now = *p.NextRunAt
	fx.svc.runDuePlans(ctx)
	all, total, _ := fx.repo.ListGroupResults(ctx, IQGroupResultFilter{PlanID: plan.ID, Page: 1, PageSize: 50})
	if total != 1 || len(all) != 1 {
		t.Fatalf("overlapping round must be skipped, got %d results", total)
	}
}

func TestIQGroupGalleryVisibility(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	visiblePlan := fx.createPlan(t, 11, "pelican")
	hiddenPlan := fx.createPlan(t, 12, "pelican")
	for _, p := range []*IQGroupPlan{visiblePlan, hiddenPlan} {
		results, _ := fx.svc.RunGroupPlanNow(ctx, p.ID)
		for i := 0; i < 4; i++ {
			r, _ := fx.repo.GetGroupResult(ctx, results[0].ID, false)
			if iqGroupTerminal(r.Status) {
				fx.svc.finalizeRound(ctx, r)
				break
			}
			fx.svc.step(ctx, r)
		}
	}
	// 用户只能看到分组 1。
	fx.svc.availableGroups = func(context.Context, int64) ([]Group, error) {
		return []Group{{ID: 1, Name: "GPT 稳定", Platform: "openai"}}, nil
	}
	groups, err := fx.svc.ListGalleryGroups(ctx, 100, "zh")
	if err != nil || len(groups) != 1 || groups[0].GroupID != 1 || groups[0].Verdict != IQGroupVerdictPassed || groups[0].ArtworkCount != 1 {
		t.Fatalf("gallery groups = %+v, %v", groups, err)
	}
	items, total, err := fx.svc.ListGalleryItems(ctx, 100, "zh", IQGalleryFilter{Page: 1, PageSize: 24})
	if err != nil || total != 1 || items[0].GroupID != 1 || items[0].PreviewURL == "" || items[0].HTML != "" {
		t.Fatalf("gallery items = %+v (%d), %v", items, total, err)
	}
	if items, _, _ := fx.svc.ListGalleryItems(ctx, 100, "zh", IQGalleryFilter{GroupID: 2, Page: 1, PageSize: 24}); len(items) != 0 {
		t.Fatalf("invisible group must not be listed: %+v", items)
	}
	hiddenResults, _, _ := fx.repo.ListGroupResults(ctx, IQGroupResultFilter{GroupID: 2, Page: 1, PageSize: 10})
	if _, err := fx.svc.GetGalleryItem(ctx, 100, "zh", hiddenResults[0].ID); !errors.Is(err, ErrIQGroupResultNotFound) {
		t.Fatalf("invisible artwork must be hidden, got %v", err)
	}
	item, err := fx.svc.GetGalleryItem(ctx, 100, "zh", items[0].ID)
	if err != nil || item.HTML == "" {
		t.Fatalf("visible artwork detail = %+v, %v", item, err)
	}

	// 关闭公开后，用户侧不再展示。
	off := false
	if _, err := fx.svc.UpdateGroupPlan(ctx, 7, visiblePlan.ID, IQGroupPlanInput{Benchmarks: visiblePlan.Benchmarks, CronExpression: visiblePlan.CronExpression, Public: &off}); err != nil {
		t.Fatal(err)
	}
	if groups, _ := fx.svc.ListGalleryGroups(ctx, 100, "zh"); len(groups) != 0 {
		t.Fatalf("private plan must not be listed: %+v", groups)
	}
}

func TestIQGroupCreatePlansValidation(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	in := func(ids ...int64) IQGroupPlanInput {
		return IQGroupPlanInput{APIKeyIDs: ids, Benchmarks: []string{"pelican"}}
	}
	if _, err := fx.svc.CreateGroupPlans(ctx, 7, in(99)); !infraerrors.IsForbidden(err) {
		t.Fatalf("someone else's key must be rejected, got %v", err)
	}
	if _, err := fx.svc.CreateGroupPlans(ctx, 7, in(11, 13)); !infraerrors.IsBadRequest(err) {
		t.Fatalf("two keys of the same group must be rejected, got %v", err)
	}
	if _, err := fx.svc.CreateGroupPlans(ctx, 7, IQGroupPlanInput{APIKeyIDs: []int64{11}, Benchmarks: []string{"candy"}}); !infraerrors.IsBadRequest(err) {
		t.Fatalf("unsupported benchmark must be rejected, got %v", err)
	}
	if _, err := fx.svc.CreateGroupPlans(ctx, 7, IQGroupPlanInput{APIKeyIDs: []int64{11}, Benchmarks: []string{"pelican"}, CronExpression: "* * * * *"}); !infraerrors.IsBadRequest(err) {
		t.Fatalf("too frequent cron must be rejected, got %v", err)
	}
	plans, err := fx.svc.CreateGroupPlans(ctx, 7, in(11, 12))
	if err != nil || len(plans) != 2 || plans[0].GroupID == plans[1].GroupID {
		t.Fatalf("multi-key create = %+v, %v", plans, err)
	}
	if _, err := fx.svc.CreateGroupPlans(ctx, 7, in(13)); !infraerrors.IsConflict(err) {
		t.Fatalf("group with an existing plan must conflict, got %v", err)
	}
	opts, err := fx.svc.ListGroupKeyOptions(ctx, 7)
	if err != nil || len(opts) != 3 {
		t.Fatalf("key options = %+v, %v", opts, err)
	}
	for _, o := range opts {
		if strings.Contains(o.MaskedKey, "secret") || o.PlanID == 0 {
			t.Fatalf("key option should be masked and linked to its group plan: %+v", o)
		}
	}
}

func TestIQGroupCancelAndAdopt(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	plan := fx.createPlan(t, 11, "pelican")
	results, _ := fx.svc.RunGroupPlanNow(ctx, plan.ID)
	r, _ := fx.repo.GetGroupResult(ctx, results[0].ID, false)
	fx.svc.step(ctx, r) // submitted → running

	// 超过 90 秒没推进的进行中记录会被认领（track 在测试里因 stopped 直接返回）。
	fx.now = fx.now.Add(2 * time.Minute)
	fx.svc.adoptStale(ctx)
	r, _ = fx.repo.GetGroupResult(ctx, r.ID, false)
	if r.NextPollAt == nil || !r.NextPollAt.Equal(fx.now) {
		t.Fatalf("stale result should be claimed, next_poll_at=%v", r.NextPollAt)
	}

	cancelled, err := fx.svc.CancelGroupResult(ctx, r.ID)
	if err != nil || cancelled.Status != IQGroupStatusCancelled {
		t.Fatalf("cancel = %+v, %v", cancelled, err)
	}
	if _, err := fx.svc.CancelGroupResult(ctx, r.ID); !infraerrors.IsConflict(err) {
		t.Fatalf("cancelling a finished result should conflict, got %v", err)
	}
	// 跟踪协程晚到的写入不能覆盖已取消的状态。
	late := *cancelled
	late.Status = IQGroupStatusSucceeded
	if updated, _ := fx.repo.UpdateGroupResult(ctx, &late); updated {
		t.Fatal("terminal result must not be overwritten")
	}
}

func TestIQManxueConfigUpdate(t *testing.T) {
	fx := newIQGroupFixture(t)
	ctx := context.Background()
	cfg, err := fx.svc.UpdateManxueConfig(ctx, IQManxueConfigUpdate{BaseURL: "https://manxue.ai/api", SiteBaseURL: "https://gw.example.com"})
	if err != nil || cfg.BaseURL != "https://manxue.ai" || cfg.SiteBaseURL != "https://gw.example.com/v1" || cfg.EffectiveSiteBaseURL != "https://gw.example.com/v1" {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
	if _, err := fx.svc.UpdateManxueConfig(ctx, IQManxueConfigUpdate{SiteBaseURL: "http://gw.example.com"}); !infraerrors.IsBadRequest(err) {
		t.Fatalf("http site url must be rejected, got %v", err)
	}
	fx.settings.v[SettingKeyIQManxueSiteBaseURL] = ""
	fx.settings.v[SettingKeyAPIBaseURL] = ""
	cfg, _ = fx.svc.GetManxueConfig(ctx)
	if cfg.EffectiveSiteBaseURL != "" || cfg.SiteBaseURLError == "" {
		t.Fatalf("missing site url should be reported: %+v", cfg)
	}
}
