export default {
  batchImageGuide: {
    title: 'Batch Image Generation',
    description: 'Submit multiple prompts in one job and download the generated images when complete'
  },
  // Home Page
  home: {
    viewOnGithub: 'View on GitHub',
    viewDocs: 'View Documentation',
    docs: 'Docs',
    switchToLight: 'Switch to Light Mode',
    switchToDark: 'Switch to Dark Mode',
    dashboard: 'Dashboard',
    login: 'Login',
    getStarted: 'Get Started',
    goToDashboard: 'Go to Dashboard',
    // User-focused value proposition
    heroSubtitle: 'One Key, All AI Models',
    heroDescription: 'No need to manage multiple subscriptions. Access Claude, GPT, Gemini and more with a single API key',
    tags: {
      subscriptionToApi: 'Subscription to API',
      stickySession: 'Session Persistence',
      realtimeBilling: 'Pay As You Go'
    },
    // Pain points section
    painPoints: {
      title: 'Sound Familiar?',
      items: {
        expensive: {
          title: 'High Subscription Costs',
          desc: 'Paying for multiple AI subscriptions that add up every month'
        },
        complex: {
          title: 'Account Chaos',
          desc: 'Managing scattered accounts and API keys across different platforms'
        },
        unstable: {
          title: 'Service Interruptions',
          desc: 'Single accounts hitting rate limits and disrupting your workflow'
        },
        noControl: {
          title: 'No Usage Control',
          desc: "Can't track where your money goes or limit team member usage"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'We Solve These Problems',
      subtitle: 'Three simple steps to stress-free AI access'
    },
    features: {
      unifiedGateway: 'One-Click Access',
      unifiedGatewayDesc: 'Get a single API key to call all connected AI models. No separate applications needed.',
      multiAccount: 'Always Reliable',
      multiAccountDesc: 'Smart routing across multiple upstream accounts with automatic failover. Say goodbye to errors.',
      balanceQuota: 'Pay What You Use',
      balanceQuotaDesc: 'Usage-based billing with quota limits. Full visibility into team consumption.'
    },
    // Comparison section
    comparison: {
      title: 'Why Choose Us?',
      headers: {
        feature: 'Comparison',
        official: 'Official Subscriptions',
        us: 'Our Platform'
      },
      items: {
        pricing: {
          feature: 'Pricing',
          official: 'Fixed monthly fee, pay even if unused',
          us: 'Pay only for what you use'
        },
        models: {
          feature: 'Model Selection',
          official: 'Single provider only',
          us: 'Switch between models freely'
        },
        management: {
          feature: 'Account Management',
          official: 'Manage each service separately',
          us: 'Unified key, one dashboard'
        },
        stability: {
          feature: 'Stability',
          official: 'Single account rate limits',
          us: 'Multi-account pool, auto-failover'
        },
        control: {
          feature: 'Usage Control',
          official: 'Not available',
          us: 'Quotas & detailed analytics'
        }
      }
    },
    providers: {
      title: 'Supported AI Models',
      description: 'One API, Multiple Choices',
      supported: 'Supported',
      soon: 'Soon',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'More'
    },
    // CTA section
    cta: {
      title: 'Ready to Get Started?',
      description: 'Sign up now and get free trial credits to experience seamless AI access',
      button: 'Sign Up Free'
    },
    star: {
      heroTitle: 'Every AI call,\nlanded safely.',
      typed1: 'Claude, GPT and Gemini behind one API',
      typed2: 'Automatic failover, requests stay online',
      typed3: 'Billed per token, pay only for what you use',
      heroDesc: 'A unified OpenAI / Anthropic compatible API, backed by smart scheduling across multiple upstream lines. Stop juggling accounts and keys, and focus on your product.',
      secondary: 'See how to connect',
      scroll: 'Scroll to explore',
      orbit: {
        eyebrow: 'Smart Routing',
        title: 'Every request\ntakes the best orbit.',
        desc: 'Once a request enters the gateway, it is routed in real time by the health, latency and load of each upstream line. If a line fails, traffic moves to the next one before you notice.',
        hint: 'Move your mouse over the orbits on the right and give them a nudge.',
        claudeDesc: 'The full Opus, Sonnet and Haiku lineup with the native Messages API. Works with Claude Code out of the box.',
        gptDesc: 'GPT and Codex models, compatible with Chat Completions and Responses APIs.',
        geminiDesc: 'The full Gemini family, with long context and multimodal capabilities.',
        antigravityDesc: 'An extra upstream line that serves as a backup channel for higher availability.'
      },
      features: {
        eyebrow: 'Core Capabilities',
        title: 'Stability comes first',
        gateway: 'One key, every model',
        gatewayDesc: 'Create an API key after signing up and call every connected model. No more signing up and topping up with each provider.',
        pool: 'Multi-line scheduling',
        poolDesc: 'Upstream accounts form a resource pool with automatic load balancing and failover, so responses keep flowing even at peak hours.',
        billing: 'Pay for what you use',
        billingDesc: 'Billed by actual token usage, with optional quota caps on every key so spending never surprises you.',
        sticky: 'Sticky sessions',
        stickyDesc: 'Each session sticks to the same upstream line for better cache hits, more coherent long chats and lower cost.',
        compat: 'Protocol compatible',
        compatDesc: 'Compatible with OpenAI, Anthropic and Gemini protocols. Point your SDKs and tools to a new address and go.'
      },
      billing: {
        eyebrow: 'Transparent Billing',
        title: 'Every call comes\nwith a clear bill.',
        desc: 'Input, output, cache writes and cache reads are metered separately. Filter by date, key and model to see the cost and latency of every request.',
        point1: 'Pay as you go, no monthly fee or minimum spend',
        point2: 'Balances and quota caps keep team usage in check',
        point3: 'Request logs update in real time for easy reconciliation'
      },
      connect: {
        eyebrow: 'Quick Start',
        title: 'Change one Base URL\nand take off.',
        desc: 'Compatible with OpenAI and Anthropic protocols. Your SDKs, Claude Code and Codex need no code changes, just the address and a key.',
        ccComment: '# Point Claude Code at the gateway, then use it as usual',
        copy: 'Copy',
        copied: 'Copied'
      },
      auth: {
        backHome: 'Back to home'
      },
      cta: {
        title: 'Your next call\nstarts here.',
        desc: 'Sign up, create a key, and make your first call in minutes.'
      }
    },
    mono: {
      kicker: 'UNIFIED AI API GATEWAY',
      nav: {
        architecture: 'Features',
        integrate: 'Quickstart',
        ecosystem: 'Tools'
      },
      heroTitle: 'One API key.\nMany AI models.',
      heroDesc: 'Connect to OpenAI, Claude and Gemini with the tools you already use. Switch models and track usage and cost for every request.',
      primaryCta: 'Get an API key',
      secondaryCta: 'View examples',
      spec1Key: '01 / Protocols',
      spec1Val: 'OpenAI · Anthropic · Gemini',
      spec2Key: '02 / Routing & Cache',
      spec2Val: 'Health-Weighted · Sticky Sessions',
      spec3Key: '03 / Verifiable',
      spec3Val: 'Live Status Board · Public IQ Gallery',
      authTitle: 'All your models.\nOne workspace.',
      authDesc: 'Manage keys, monitor usage and track costs by model.',
      authSpec1: 'UPTIME 99.98%',
      authSpec2: 'CACHE SAVING UP TO 90%',
      authSpec3: 'TLS 1.3',
      metrics: {
        m1Num: 'Native APIs',
        m1Label: 'Use your existing SDKs and tools.',
        m2Num: 'Smart routing',
        m2Label: 'Select routes by latency and health.',
        m3Num: 'Prompt caching',
        m3Label: 'Reuse context across requests.',
        m4Num: 'Usage insights',
        m4Label: 'See costs by key and model.'
      },
      chapters: {
        label: '01 / CORE ARCHITECTURE',
        title: 'Inside a request',
        desc: 'Explore examples of routing, caching, model checks and billing.',
        c1Title: 'Health-Weighted Routing & Failover',
        c1Desc: 'Continuously scores upstream latency, rate limits, and success rates to dynamically weight traffic and switch seamlessly on faults.',
        c1PanelTitle: 'Upstream Node Health Weights',
        c1PanelBadge: 'Auto-Weighted',
        c1Row1Meta: 'Weight 48% · Score 99.4',
        c1Row2Meta: 'Weight 34% · Score 97.8',
        c1Row3Meta: 'Weight 18% · Score 95.1',
        c1Stat1Label: 'Failover',
        c1Stat1Val: '< 80 ms',
        c1Stat2Label: 'Health Probe',
        c1Stat2Val: 'Every 10s',
        c1Stat3Label: 'Active Pool',
        c1Stat3Val: '3 / 3 Online',
        c2Title: 'Sticky Sessions & Prompt Cache',
        c2Desc: 'Anchors multi-turn sessions to the same upstream instance, achieving high cache hit rates in Claude Code and Cursor while cutting input costs.',
        c2PanelTitle: '120K Context Coding Turn Cost Comparison',
        c2PanelBadge: 'Sticky Session',
        c2Row1Label: 'Stateless forwarding (frequent cache misses)',
        c2Row1Val: '$0.48 / turn',
        c2Row2Label: 'Gateway sticky session (86% cache hit)',
        c2Row2Val: '$0.09 / turn',
        c2Stat1Label: 'Cache Hit',
        c2Stat1Val: '86%',
        c2Stat2Label: 'Cost Saved',
        c2Stat2Val: '-81%',
        c2Stat3Label: 'Sticky TTL',
        c2Stat3Val: '15 min',
        c3Title: 'Automated Model IQ Gallery',
        c3Desc: 'Scheduled reasoning, coding, and SVG geometry evaluations across model groups—results and artifacts are published transparently.',
        c3PanelTitle: 'Latest Group IQ Inspection',
        c3PanelBadge: 'Verified Live',
        c3Row1Label: 'Claude Opus 4.5 · Reasoning & Geometric SVG',
        c3Row2Label: 'GPT-5 / Codex · Engineering Refactoring',
        c3Row3Label: 'Gemini 2.5 Pro · Long-Context Retrieval',
        c3Stat1Label: 'Cadence',
        c3Stat1Val: 'Hourly',
        c3Stat2Label: 'Pass Rate',
        c3Stat2Val: '100%',
        c3Stat3Label: 'Artifacts',
        c3Stat3Val: 'Public Live',
        c4Title: '4-Dimensional Token Ledger & Key Caps',
        c4Desc: 'Meters input, output, cache write, and cache read independently. Assign per-key spend caps and model groups for effortless governance.',
        c4PanelTitle: 'Per-Request 4D Token Breakdown',
        c4CostLabel: 'Actual Cost',
        c4FooterMeta: 'claude-sonnet-4-5 · 1.24s latency · 95.6% cache hit'
      },
      integrate: {
        label: '02 / DROP-IN COMPATIBILITY',
        title: 'Change one Base URL.\nShip immediately.',
        desc: 'Strictly compliant with official OpenAI, Anthropic, and Gemini APIs. Point Claude Code, Codex CLI, Cursor, or any SDK to the gateway and go.',
        tag1: 'HTTP/2 & SSE',
        tag2: 'WebSocket Passthrough',
        tag3: 'Zero Lock-in',
        baseUrlLabel: 'Base URL'
      },
      ecosystem: {
        label: '03 / PLATFORM ECOSYSTEM',
        title: 'Tools for working with models',
        desc: 'Compare models, inspect channel health and generate images in batches.',
        e1Title: 'Public Channel Status Board',
        e1Desc: '24/7 automated probes with retries, exposing per-model latency and availability history openly.',
        e1Action: 'View live status',
        e2Title: 'Model Plaza & MCP Hub',
        e2Desc: 'Compare pricing, context windows, and capabilities in one place with ready-to-use MCP integrations.',
        e2Action: 'Explore Model Plaza',
        e3Title: 'Batch Image Workbench',
        e3Desc: 'Submit multiple prompts concurrently, track progress, and export assets in one click.',
        e3Action: 'Open Workbench',
        e4Title: 'Affiliate Rebates & Daily Check-in',
        e4Desc: 'Transparent tiered commission rebates, withdrawal management, and daily rewards.',
        e4Action: 'View affiliate program'
      },
      closing: {
        label: 'READY TO DEPLOY',
        title: 'Connect your first model.',
        primaryCta: 'Get started',
        secondaryCta: 'Open Console'
      }
    },
    footer: {
      allRightsReserved: 'All rights reserved.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key Usage',
    subtitle: 'Enter your API Key to view real-time spending and usage status',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Query',
    querying: 'Querying...',
    privacyNote: 'Your Key is processed locally in the browser and will not be stored',
    dateRange: 'Date Range:',
    dateRangeToday: 'Today',
    dateRange7d: '7 Days',
    dateRange30d: '30 Days',
    dateRange90d: '90 Days',
    dateRangeCustom: 'Custom',
    apply: 'Apply',
    used: 'Used',
    detailInfo: 'Detail Information',
    tokenStats: 'Token Statistics',
    dailyDetail: 'Daily Detail',
    modelStats: 'Model Usage Statistics',
    // Table headers
    date: 'Date',
    model: 'Model',
    requests: 'Requests',
    inputTokens: 'Input Tokens',
    outputTokens: 'Output Tokens',
    cacheCreationTokens: 'Cache Creation',
    cacheReadTokens: 'Cache Read',
    cacheWriteTokens: 'Cache Write',
    totalTokens: 'Total Tokens',
    cost: 'Cost',
    // Status
    quotaMode: 'Key Quota Mode',
    walletBalance: 'Wallet Balance',
    // Ring card titles
    totalQuota: 'Total Quota',
    limit5h: '5-Hour Limit',
    limitDaily: 'Daily Limit',
    limit7d: '7-Day Limit',
    limitWeekly: 'Weekly Limit',
    limitMonthly: 'Monthly Limit',
    // Detail rows
    remainingQuota: 'Remaining Quota',
    expiresAt: 'Expires At',
    todayExpires: '(expires today)',
    daysLeft: '({days} days)',
    usedQuota: 'Used Quota',
    resetNow: 'Resetting soon',
    subscriptionType: 'Subscription Type',
    billingType: 'Billing Type',
    subscriptionExpires: 'Subscription Expires',
    // Usage stat cells
    todayRequests: 'Today Requests',
    todayInputTokens: 'Today Input',
    todayOutputTokens: 'Today Output',
    todayTokens: 'Today Tokens',
    todayCacheCreation: 'Today Cache Creation',
    todayCacheRead: 'Today Cache Read',
    todayCost: 'Today Cost',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Total Requests',
    totalInputTokens: 'Total Input',
    totalOutputTokens: 'Total Output',
    totalTokensLabel: 'Total Tokens',
    totalCacheCreation: 'Total Cache Creation',
    totalCacheRead: 'Total Cache Read',
    totalCost: 'Total Cost',
    avgDuration: 'Avg Duration',
    // Messages
    enterApiKey: 'Please enter an API Key',
    querySuccess: 'Query successful',
    queryFailed: 'Query failed',
    queryFailedRetry: 'Query failed, please try again later',
    noDailyUsage: 'No daily usage data',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API Setup',
    description: 'Configure your Sub2API instance',
    database: {
      title: 'Database Configuration',
      description: 'Connect to your PostgreSQL database',
      host: 'Host',
      port: 'Port',
      username: 'Username',
      password: 'Password',
      databaseName: 'Database Name',
      sslMode: 'SSL Mode',
      passwordPlaceholder: 'Password',
      ssl: {
        disable: 'Disable',
        require: 'Require',
        verifyCa: 'Verify CA',
        verifyFull: 'Verify Full'
      }
    },
    redis: {
      title: 'Redis Configuration',
      description: 'Connect to your Redis server',
      host: 'Host',
      port: 'Port',
      username: 'Username (optional)',
      password: 'Password (optional)',
      database: 'Database',
      usernamePlaceholder: 'Leave empty for default user',
      passwordPlaceholder: 'Password',
      enableTls: 'Enable TLS',
      enableTlsHint: 'Use TLS when connecting to Redis (public CA certs)'
    },
    admin: {
      title: 'Admin Account',
      description: 'Create your administrator account',
      email: 'Email',
      password: 'Password',
      confirmPassword: 'Confirm Password',
      passwordPlaceholder: 'Min 8 characters',
      confirmPasswordPlaceholder: 'Confirm password',
      passwordMismatch: 'Passwords do not match'
    },
    ready: {
      title: 'Ready to Install',
      description: 'Review your configuration and complete setup',
      database: 'Database',
      redis: 'Redis',
      adminEmail: 'Admin Email'
    },
    status: {
      testing: 'Testing...',
      success: 'Connection Successful',
      testConnection: 'Test Connection',
      installing: 'Installing...',
      completeInstallation: 'Complete Installation',
      completed: 'Installation completed!',
      redirecting: 'Redirecting to login page...',
      restarting: 'Service is restarting, please wait...',
      timeout: 'Service restart is taking longer than expected. Please refresh the page manually.'
    }
  },

  // Common
}
