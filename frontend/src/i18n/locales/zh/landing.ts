export default {
  batchImageGuide: {
    title: '图片批量生成',
    description: '一次提交多条提示词，任务完成后可统一下载图片结果'
  },
  // Home Page
  home: {
    viewOnGithub: '在 GitHub 上查看',
    viewDocs: '查看文档',
    docs: '文档',
    switchToLight: '切换到浅色模式',
    switchToDark: '切换到深色模式',
    dashboard: '控制台',
    login: '登录',
    getStarted: '立即开始',
    goToDashboard: '进入控制台',
    // 新增：面向用户的价值主张
    heroSubtitle: '一个密钥，畅用多个 AI 模型',
    heroDescription: '无需管理多个订阅账号，一站式接入 Claude、GPT、Gemini 等主流 AI 服务',
    tags: {
      subscriptionToApi: '订阅转 API',
      stickySession: '会话保持',
      realtimeBilling: '按量计费'
    },
    // 用户痛点区块
    painPoints: {
      title: '你是否也遇到这些问题？',
      items: {
        expensive: {
          title: '订阅费用高',
          desc: '每个 AI 服务都要单独订阅，每月支出越来越多'
        },
        complex: {
          title: '多账号难管理',
          desc: '不同平台的账号、密钥分散各处，管理起来很麻烦'
        },
        unstable: {
          title: '服务不稳定',
          desc: '单一账号容易触发限制，影响正常使用'
        },
        noControl: {
          title: '用量无法控制',
          desc: '不知道钱花在哪了，也无法限制团队成员的使用'
        }
      }
    },
    // 解决方案区块
    solutions: {
      title: '我们帮你解决',
      subtitle: '简单三步，开始省心使用 AI'
    },
    features: {
      unifiedGateway: '一键接入',
      unifiedGatewayDesc: '获取一个 API 密钥，即可调用所有已接入的 AI 模型，无需分别申请。',
      multiAccount: '稳定可靠',
      multiAccountDesc: '智能调度多个上游账号，自动切换和负载均衡，告别频繁报错。',
      balanceQuota: '用多少付多少',
      balanceQuotaDesc: '按实际使用量计费，支持设置配额上限，团队用量一目了然。'
    },
    // 优势对比
    comparison: {
      title: '为什么选择我们？',
      headers: {
        feature: '对比项',
        official: '官方订阅',
        us: '本平台'
      },
      items: {
        pricing: {
          feature: '付费方式',
          official: '固定月费，用不完也付',
          us: '按量付费，用多少付多少'
        },
        models: {
          feature: '模型选择',
          official: '单一服务商',
          us: '多模型随意切换'
        },
        management: {
          feature: '账号管理',
          official: '每个服务单独管理',
          us: '统一密钥，一站管理'
        },
        stability: {
          feature: '服务稳定性',
          official: '单账号易触发限制',
          us: '多账号池，自动切换'
        },
        control: {
          feature: '用量控制',
          official: '无法限制',
          us: '可设配额、查明细'
        }
      }
    },
    providers: {
      title: '已支持的 AI 模型',
      description: '一个 API，多种选择',
      supported: '已支持',
      soon: '即将推出',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: '更多'
    },
    // CTA 区块
    cta: {
      title: '准备好开始了吗？',
      description: '注册即可获得免费试用额度，体验一站式 AI 服务',
      button: '免费注册'
    },
    star: {
      heroTitle: '让每一次 AI 调用，\n都稳稳抵达。',
      typed1: 'Claude、GPT、Gemini，一个接口全部调用',
      typed2: '上游异常自动切换，请求不掉线',
      typed3: '按 token 计费，用多少付多少',
      heroDesc: '统一的 OpenAI / Anthropic 兼容接口，背后是多条上游线路的智能调度。不用再管理一堆账号和密钥，专心做你的产品。',
      secondary: '查看接入方式',
      scroll: '向下探索',
      orbit: {
        eyebrow: '智能路由',
        title: '每个请求，\n都走最优的星轨。',
        desc: '请求进入网关后，会根据各条上游的健康度、延迟与负载实时选路；某条线路出现异常，自动切到下一条，你几乎感觉不到。',
        hint: '把鼠标移到右侧星轨上，拨动看看。',
        claudeDesc: 'Opus、Sonnet、Haiku 全系列，原生 Messages 接口，Claude Code 开箱即用。',
        gptDesc: 'GPT 与 Codex 系列，兼容 Chat Completions 和 Responses 接口。',
        geminiDesc: 'Gemini 全系列，长上下文与多模态能力完整可用。',
        antigravityDesc: '额外的上游线路，作为补充通道进一步提升可用性。'
      },
      features: {
        eyebrow: '核心能力',
        title: '稳定，是一切的起点',
        gateway: '一把密钥，全部模型',
        gatewayDesc: '注册即可创建 API 密钥，调用所有已接入的模型，不必再逐家申请账号、分别充值。',
        pool: '多线路调度',
        poolDesc: '多个上游账号组成资源池，自动负载均衡与故障切换，高峰期也能稳定出字。',
        billing: '用多少，付多少',
        billingDesc: '按实际 token 用量计费，可以为每把密钥设置额度上限，花费始终心里有数。',
        sticky: '会话保持',
        stickyDesc: '同一会话固定走同一条上游，缓存命中更高，长对话更连贯，也更省钱。',
        compat: '协议兼容',
        compatDesc: '兼容 OpenAI、Anthropic、Gemini 三种协议，现有 SDK 和工具改个地址就能用。'
      },
      billing: {
        eyebrow: '透明计费',
        title: '每一次调用，\n都有一笔清楚的账。',
        desc: '输入、输出、缓存写入与缓存读取分开计量。按日期、密钥、模型筛选，每一笔花费和耗时都查得到。',
        point1: '按量付费，没有月费，也没有最低消费',
        point2: '余额与额度上限，团队用量不失控',
        point3: '请求明细实时更新，对账一目了然'
      },
      connect: {
        eyebrow: '快速接入',
        title: '改一个 Base URL，\n就能起飞。',
        desc: '兼容 OpenAI 与 Anthropic 协议。现有的 SDK、Claude Code、Codex 不用改一行代码，填上地址和密钥即可。',
        ccComment: '# 把 Claude Code 指向网关，其余照常使用',
        copy: '复制',
        copied: '已复制'
      },
      auth: {
        backHome: '返回首页'
      },
      cta: {
        title: '下一次调用，\n从这里出发。',
        desc: '注册后即可创建密钥，几分钟内完成第一次调用。'
      }
    },
    mono: {
      kicker: 'UNIFIED AI API GATEWAY',
      nav: {
        architecture: '网关能力',
        integrate: '快速接入',
        ecosystem: '平台工具'
      },
      heroTitle: '一把密钥，\n连接主流 AI 模型。',
      heroDesc: '通过统一 API 调用 OpenAI、Claude 和 Gemini。沿用熟悉的开发工具，随时切换模型，按请求查看用量和费用。',
      primaryCta: '获取 API 密钥',
      secondaryCta: '查看接入示例',
      spec1Key: '01 / 原生协议',
      spec1Val: 'OpenAI · Anthropic · Gemini',
      spec2Key: '02 / 调度与缓存',
      spec2Val: '多线健康加权 · 粘性会话缓存',
      spec3Key: '03 / 透明可验证',
      spec3Val: '实时状态看板 · 公开测智画廊',
      authTitle: '一处管理，\n每一次模型调用。',
      authDesc: '管理密钥、查看用量，跟踪每个模型的调用成本。',
      authSpec1: 'UPTIME 99.98%',
      authSpec2: 'CACHE SAVING UP TO 90%',
      authSpec3: 'TLS 1.3',
      metrics: {
        m1Num: '原生协议',
        m1Label: '沿用现有 SDK 和调用方式',
        m2Num: '智能路由',
        m2Label: '按延迟和可用性选择线路',
        m3Num: '会话缓存',
        m3Label: '复用上下文，减少重复输入',
        m4Num: '用量明细',
        m4Label: '按密钥和模型追踪开销'
      },
      chapters: {
        label: '01 / CORE ARCHITECTURE',
        title: '一次请求，如何抵达模型',
        desc: '从线路选择到费用明细，点击查看每个环节的示例。',
        c1Title: '健康分加权与自动容灾',
        c1Desc: '持续评估上游延迟、限流与成功率动态调权；主线路遇异常时毫秒级切至热备节点，长任务不断线。',
        c1PanelTitle: '上游节点健康权重分布',
        c1PanelBadge: '动态加权中',
        c1Row1Meta: '权重 48% · 99.4 分',
        c1Row2Meta: '权重 34% · 97.8 分',
        c1Row3Meta: '权重 18% · 95.1 分',
        c1Stat1Label: '故障切换',
        c1Stat1Val: '< 80 ms',
        c1Stat2Label: '健康探活',
        c1Stat2Val: '10 s / 次',
        c1Stat3Label: '在线节点',
        c1Stat3Val: '3 / 3 正常',
        c2Title: '粘性会话与 Prompt Cache',
        c2Desc: '同一对话自动锚定同一上游实例，高频使用 Claude Code 或 Cursor 时缓存命中率高达 86%，显著压降 Token 费用。',
        c2PanelTitle: '120K 上下文编码会话单轮成本对比',
        c2PanelBadge: 'Sticky Session',
        c2Row1Label: '普通随机转发（缓存频繁失效）',
        c2Row1Val: '$0.48 / 轮',
        c2Row2Label: '统一网关粘性会话（86% 缓存命中）',
        c2Row2Val: '$0.09 / 轮',
        c2Stat1Label: '缓存命中',
        c2Stat1Val: '86%',
        c2Stat2Label: '单轮节省',
        c2Stat2Val: '-81%',
        c2Stat3Label: '粘性窗口',
        c2Stat3Val: '15 min',
        c3Title: '自动化真模型测智画廊',
        c3Desc: '定时对各渠道执行推理、编程与 SVG 几何视觉评测，所有分数与样本公开展示，让满血真模型可验证。',
        c3PanelTitle: '分组测智画廊最新巡检',
        c3PanelBadge: '自动验真',
        c3Row1Label: 'Claude Opus 4.5 · 推理与几何 SVG',
        c3Row2Label: 'GPT-5 / Codex · 工程代码重构',
        c3Row3Label: 'Gemini 2.5 Pro · 超长上下文检索',
        c3Stat1Label: '巡检频率',
        c3Stat1Val: '每小时',
        c3Stat2Label: '验真通过',
        c3Stat2Val: '100%',
        c3Stat3Label: '样本留痕',
        c3Stat3Val: '实时公开',
        c4Title: '四维 Token 精算与密钥限额',
        c4Desc: '输入、输出、缓存写入与缓存读取分项计量。可按密钥独立设定额度上限与模型分组，团队成本一目了然。',
        c4PanelTitle: '单次请求四维透明账本',
        c4CostLabel: '实际费用',
        c4FooterMeta: 'claude-sonnet-4-5 · 耗时 1.24s · 缓存命中 95.6%'
      },
      integrate: {
        label: '02 / DROP-IN COMPATIBILITY',
        title: '改一行地址，\n无缝接入现有工具。',
        desc: '完全遵循 OpenAI、Anthropic 与 Gemini 官方接口规范。Claude Code、Codex CLI、Cursor 与自研 Agent 填上网关地址与密钥即可工作。',
        tag1: 'HTTP/2 & SSE',
        tag2: 'WebSocket 透传',
        tag3: 'Zero Lock-in',
        baseUrlLabel: 'Base URL'
      },
      ecosystem: {
        label: '03 / PLATFORM ECOSYSTEM',
        title: '从模型选择到用量管理',
        desc: '查看渠道状态、比较模型，或进入工作台批量生成图片。',
        e1Title: '公开渠道状态看板',
        e1Desc: '24 小时自动探活重试，逐模型呈现延迟与可用率曲线，服务质量完全透明。',
        e1Action: '查看实时状态',
        e2Title: '模型广场与 MCP 中心',
        e2Desc: '一站浏览全站模型定价、上下文窗口与协议能力，开箱即用 MCP 服务集成。',
        e2Action: '探索模型广场',
        e3Title: '批量图片生成工作台',
        e3Desc: '一次提交多条提示词并发生成、进度追踪与统一打包下载，加速多模态创作。',
        e3Action: '进入工作台',
        e4Title: '推广返佣与每日签到',
        e4Desc: '透明的阶梯消费返佣、在线提现审核与每日签到奖励，让优质基础设施持续共赢。',
        e4Action: '了解推广计划'
      },
      closing: {
        label: 'READY TO DEPLOY',
        title: '接入你的第一个模型。',
        primaryCta: '开始使用',
        secondaryCta: '进入控制台'
      }
    },
    footer: {
      allRightsReserved: '保留所有权利。'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key 用量查询',
    subtitle: '输入您的 API Key 以查看实时消费金额与使用状态',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: '查询',
    querying: '查询中...',
    privacyNote: '您的 Key 仅在浏览器本地处理，不会被存储',
    dateRange: '统计范围:',
    dateRangeToday: '今日',
    dateRange7d: '7 天',
    dateRange30d: '30 天',
    dateRange90d: '90 天',
    dateRangeCustom: '自定义',
    apply: '应用',
    used: '已使用',
    detailInfo: '详细信息',
    tokenStats: 'Token 统计',
    dailyDetail: '按日明细',
    modelStats: '模型用量统计',
    // Table headers
    date: '日期',
    model: '模型',
    requests: '请求数',
    inputTokens: '输入 Tokens',
    outputTokens: '输出 Tokens',
    cacheCreationTokens: '缓存创建',
    cacheReadTokens: '缓存读取',
    cacheWriteTokens: '缓存写入',
    totalTokens: '总 Tokens',
    cost: '费用',
    // Status
    quotaMode: 'Key 限额模式',
    walletBalance: '钱包余额',
    // Ring card titles
    totalQuota: '总额度',
    limit5h: '5 小时限额',
    limitDaily: '日限额',
    limit7d: '7 天限额',
    limitWeekly: '周限额',
    limitMonthly: '月限额',
    // Detail rows
    remainingQuota: '剩余额度',
    expiresAt: '过期时间',
    todayExpires: '(今日到期)',
    daysLeft: '({days} 天)',
    usedQuota: '已用额度',
    resetNow: '即将重置',
    subscriptionType: '订阅类型',
    billingType: '计费方式',
    subscriptionExpires: '订阅到期',
    // Usage stat cells
    todayRequests: '今日请求',
    todayInputTokens: '今日输入',
    todayOutputTokens: '今日输出',
    todayTokens: '今日 Tokens',
    todayCacheCreation: '今日缓存创建',
    todayCacheRead: '今日缓存读取',
    todayCost: '今日费用',
    rpmTpm: 'RPM / TPM',
    totalRequests: '累计请求',
    totalInputTokens: '累计输入',
    totalOutputTokens: '累计输出',
    totalTokensLabel: '累计 Tokens',
    totalCacheCreation: '累计缓存创建',
    totalCacheRead: '累计缓存读取',
    totalCost: '累计费用',
    avgDuration: '平均耗时',
    // Messages
    enterApiKey: '请输入 API Key',
    querySuccess: '查询成功',
    queryFailed: '查询失败',
    queryFailedRetry: '查询失败，请稍后重试',
    noDailyUsage: '暂无按日用量数据',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API 安装向导',
    description: '配置您的 Sub2API 实例',
    database: {
      title: '数据库配置',
      description: '连接到您的 PostgreSQL 数据库',
      host: '主机',
      port: '端口',
      username: '用户名',
      password: '密码',
      databaseName: '数据库名称',
      sslMode: 'SSL 模式',
      passwordPlaceholder: '密码',
      ssl: {
        disable: '禁用',
        require: '要求',
        verifyCa: '验证 CA',
        verifyFull: '完全验证'
      }
    },
    redis: {
      title: 'Redis 配置',
      description: '连接到您的 Redis 服务器',
      host: '主机',
      port: '端口',
      username: '用户名（可选）',
      password: '密码（可选）',
      database: '数据库',
      usernamePlaceholder: '默认用户留空',
      passwordPlaceholder: '密码',
      enableTls: '启用 TLS',
      enableTlsHint: '连接 Redis 时使用 TLS（公共 CA 证书）'
    },
    admin: {
      title: '管理员账户',
      description: '创建您的管理员账户',
      email: '邮箱',
      password: '密码',
      confirmPassword: '确认密码',
      passwordPlaceholder: '至少 8 个字符',
      confirmPasswordPlaceholder: '确认密码',
      passwordMismatch: '密码不匹配'
    },
    ready: {
      title: '准备安装',
      description: '检查您的配置并完成安装',
      database: '数据库',
      redis: 'Redis',
      adminEmail: '管理员邮箱'
    },
    status: {
      testing: '测试中...',
      success: '连接成功',
      testConnection: '测试连接',
      installing: '安装中...',
      completeInstallation: '完成安装',
      completed: '安装完成！',
      redirecting: '正在跳转到登录页面...',
      restarting: '服务正在重启，请稍候...',
      timeout: '服务重启时间超出预期，请手动刷新页面。'
    }
  },

  // Common
}
