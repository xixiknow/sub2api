<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-terra-bg text-terra-ink dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-terra-line px-4 py-3.5 sm:px-6 dark:border-dark-600/80">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-2.5">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
            class="h-8 w-8 shrink-0 object-contain"
          />
          <span class="min-w-0 truncate brand-name">{{ siteName }}</span>
        </div>
        <DayNightSky variant="header" class="-my-3.5 hidden sm:block" />
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-1.5">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md text-terra-muted hover:bg-black/[0.045] hover:text-terra-ink dark:text-dark-300 dark:hover:bg-white/[0.06] dark:hover:text-white"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-9 shrink-0 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium text-terra-muted hover:bg-black/[0.045] hover:text-terra-ink dark:text-dark-300 dark:hover:bg-white/[0.06] dark:hover:text-white"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md text-terra-muted hover:bg-black/[0.045] hover:text-terra-ink dark:text-dark-300 dark:hover:bg-white/[0.06] dark:hover:text-white"
            :title="landingDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleLandingTheme"
          >
            <Icon v-if="landingDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="btn btn-primary btn-sm ml-1 min-h-9"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img
          :src="siteLogo || '/logo.svg'"
          alt="Logo"
          class="mx-auto mb-6 h-16 w-16 object-contain"
        />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-semibold tracking-tight md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-terra-muted dark:text-dark-300">{{ siteSubtitle }}</p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="btn btn-primary btn-lg mt-8"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <footer class="min-w-0 border-t border-terra-line px-4 py-5 text-center text-sm text-terra-muted [overflow-wrap:anywhere] sm:px-6 dark:border-dark-600/80 dark:text-dark-400">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <!-- Default Home Page: Pure Monochrome Full-Bleed Architectural Flagship -->
  <div v-else class="mono-home min-h-screen" :class="{ dark: landingDark }">
    <!-- Sticky Full-Width Header -->
    <header ref="header" class="mh-header sticky top-0 z-40" @keydown.esc="closeMenu">
      <div class="mh-fluid flex h-[72px] items-center justify-between gap-2">
        <router-link to="/home" class="flex min-w-0 items-center gap-2.5">
          <img :src="siteLogo || '/logo.svg'" alt="" class="h-8 w-8 shrink-0 object-contain" />
          <span class="brand-name truncate">{{ siteName }}</span>
        </router-link>

        <button
          ref="menuButton"
          type="button"
          class="order-last grid h-10 w-10 shrink-0 place-items-center rounded-md hover:bg-[var(--mh-hover)] lg:hidden"
          :aria-label="t('common.toggleMenu')"
          :aria-expanded="menuOpen"
          aria-controls="home-links"
          @click="menuOpen = !menuOpen"
        >
          <Icon name="menu" size="md" />
        </button>
        <nav
          id="home-links"
          class="mh-links items-center gap-1 lg:flex"
          :class="menuOpen ? 'flex' : 'hidden'"
        >
          <a href="#chapters" class="mh-menu-link" @click.prevent="scrollToSection('chapters')">{{ t('home.mono.nav.architecture') }}</a>
          <a href="#integrate" class="mh-menu-link" @click.prevent="scrollToSection('integrate')">{{ t('home.mono.nav.integrate') }}</a>
          <a href="#ecosystem" class="mh-menu-link" @click.prevent="scrollToSection('ecosystem')">{{ t('home.mono.nav.ecosystem') }}</a>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza" class="mh-menu-link">
            {{ t('nav.modelPlaza') }}
          </router-link>
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="mh-menu-link"
          >
            {{ t('home.docs') }}
          </a>
          <div class="ml-auto lg:hidden"><LocaleSwitcher /></div>
        </nav>

        <div class="ml-auto flex shrink-0 items-center gap-1 lg:ml-0 lg:gap-2">
          <div class="hidden lg:block"><LocaleSwitcher /></div>
          <button
            type="button"
            class="mh-icon-btn"
            :title="landingDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleLandingTheme"
          >
            <Icon v-if="landingDark" name="sun" size="sm" />
            <Icon v-else name="moon" size="sm" />
          </button>

          <router-link
            v-if="isAuthenticated"
            :to="dashboardPath"
            class="mh-btn mh-btn-primary mh-btn-sm ml-1"
          >
            <span class="flex h-5 w-5 items-center justify-center rounded text-[11px] font-semibold bg-white/15 dark:bg-black/15">
              {{ userInitial }}
            </span>
            <span>{{ t('home.dashboard') }}</span>
          </router-link>
          <template v-else>
            <router-link v-if="canRegister" to="/login" class="mh-btn mh-btn-ghost mh-btn-sm">
              {{ t('home.login') }}
            </router-link>
            <router-link :to="ctaTarget" :class="{ 'mh-register': canRegister }" class="mh-btn mh-btn-primary mh-btn-sm">
              {{ canRegister ? t('home.getStarted') : t('home.login') }}
            </router-link>
          </template>
        </div>
      </div>
    </header>

    <main>
      <section class="mh-hero">
        <RidgeLandscape class="mh-landscape" :dark="landingDark" />
        <div class="mh-fluid relative">
          <div class="mh-eyebrow">{{ t('home.mono.kicker') }}</div>
          <h1 class="mh-hero-h1">{{ t('home.mono.heroTitle') }}</h1>
          <p class="mh-hero-desc">{{ t('home.mono.heroDesc') }}</p>
          <div class="mt-8 flex flex-wrap items-center gap-3">
            <router-link :to="ctaTarget" class="mh-btn mh-btn-primary mh-btn-lg">
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.mono.primaryCta') }}
              <Icon name="arrowRight" size="sm" />
            </router-link>
            <a href="#integrate" class="mh-btn mh-btn-outline mh-btn-lg" @click.prevent="scrollToSection('integrate')">
              <span class="font-mono text-sm" aria-hidden="true">&lt;/&gt;</span>
              {{ t('home.mono.secondaryCta') }}
            </a>
          </div>
        </div>
      </section>

      <section class="mh-rail-section">
        <div class="mh-fluid mh-rail-grid-4">
          <div v-for="m in metricItems" :key="m.key" class="mh-rail-cell">
            <div class="mh-rail-num">{{ m.num }}</div>
            <div class="mh-rail-label">{{ m.label }}</div>
          </div>
        </div>
      </section>

      <!-- ACT 3: FULL-WIDTH INTERACTIVE 4-CHAPTER ARCHITECTURE STAGE -->
      <section id="chapters" class="mh-section">
        <div class="mh-fluid">
          <div v-reveal class="mh-sec-head-split">
            <div>
              <div class="mh-sec-label">{{ t('home.mono.chapters.label') }}</div>
              <h2 class="mh-sec-h2">{{ t('home.mono.chapters.title') }}</h2>
            </div>
            <p class="mh-sec-p">{{ t('home.mono.chapters.desc') }}</p>
          </div>

          <div v-reveal class="mh-chapters">
            <div class="mh-chapter-list">
              <button
                v-for="(ch, idx) in chapters"
                :key="ch.key"
                type="button"
                class="mh-chapter-btn"
                :class="{ active: activeChapter === idx }"
                @click="activeChapter = idx"
              >
                <div class="flex items-center gap-3.5">
                  <span class="font-mono text-xs text-[var(--mh-ink-3)]">{{ ch.num }}</span>
                  <span class="text-[15.5px] font-semibold text-[var(--mh-ink)]">{{ ch.title }}</span>
                </div>
                <div class="mh-chapter-desc">{{ ch.desc }}</div>
              </button>
            </div>

            <div class="mh-chapter-stage">
              <!-- Chapter 0: Health Weights -->
              <div v-if="activeChapter === 0" key="ch-0" class="mh-vis-card">
                <div class="flex items-center justify-between gap-3">
                  <span class="text-[14.5px] font-semibold text-[var(--mh-ink)]">{{ t('home.mono.chapters.c1PanelTitle') }}</span>
                  <span class="mh-tag mh-tag-ok font-mono">{{ t('home.mono.chapters.c1PanelBadge') }}</span>
                </div>
                <div class="mt-5 space-y-4">
                  <div>
                    <div class="mb-1.5 flex justify-between text-[13px]">
                      <span>us-east-claude-01</span>
                      <span class="font-mono text-[var(--mh-ink-2)]">{{ t('home.mono.chapters.c1Row1Meta') }}</span>
                    </div>
                    <div class="mh-meter-track"><div class="mh-meter-fill" style="width: 94%"></div></div>
                  </div>
                  <div>
                    <div class="mb-1.5 flex justify-between text-[13px]">
                      <span>jp-tokyo-claude-02</span>
                      <span class="font-mono text-[var(--mh-ink-2)]">{{ t('home.mono.chapters.c1Row2Meta') }}</span>
                    </div>
                    <div class="mh-meter-track"><div class="mh-meter-fill" style="width: 76%"></div></div>
                  </div>
                  <div>
                    <div class="mb-1.5 flex justify-between text-[13px]">
                      <span>eu-west-backup-03</span>
                      <span class="font-mono text-[var(--mh-ink-2)]">{{ t('home.mono.chapters.c1Row3Meta') }}</span>
                    </div>
                    <div class="mh-meter-track"><div class="mh-meter-fill" style="width: 52%"></div></div>
                  </div>
                </div>
                <div class="mh-vis-stats">
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c1Stat1Label') }}</div>
                    <div class="mh-vis-stat-val">{{ t('home.mono.chapters.c1Stat1Val') }}</div>
                  </div>
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c1Stat2Label') }}</div>
                    <div class="mh-vis-stat-val">{{ t('home.mono.chapters.c1Stat2Val') }}</div>
                  </div>
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c1Stat3Label') }}</div>
                    <div class="mh-vis-stat-val mh-vis-stat-ok">{{ t('home.mono.chapters.c1Stat3Val') }}</div>
                  </div>
                </div>
              </div>

              <!-- Chapter 1: Prompt Cache Savings -->
              <div v-else-if="activeChapter === 1" key="ch-1" class="mh-vis-card">
                <div class="flex items-center justify-between gap-3">
                  <span class="text-[14.5px] font-semibold text-[var(--mh-ink)]">{{ t('home.mono.chapters.c2PanelTitle') }}</span>
                  <span class="mh-tag font-mono">{{ t('home.mono.chapters.c2PanelBadge') }}</span>
                </div>
                <div class="mt-6 space-y-5">
                  <div>
                    <div class="mb-1.5 flex justify-between text-[13px]">
                      <span class="text-[var(--mh-ink-2)]">{{ t('home.mono.chapters.c2Row1Label') }}</span>
                      <span class="font-mono">{{ t('home.mono.chapters.c2Row1Val') }}</span>
                    </div>
                    <div class="mh-meter-track"><div class="mh-meter-fill opacity-25" style="width: 100%"></div></div>
                  </div>
                  <div>
                    <div class="mb-1.5 flex justify-between text-[13px]">
                      <strong class="font-semibold text-[var(--mh-ink)]">{{ t('home.mono.chapters.c2Row2Label') }}</strong>
                      <strong class="font-mono font-semibold text-[var(--mh-ink)]">{{ t('home.mono.chapters.c2Row2Val') }}</strong>
                    </div>
                    <div class="mh-meter-track"><div class="mh-meter-fill" style="width: 19%"></div></div>
                  </div>
                </div>
                <div class="mh-vis-stats">
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c2Stat1Label') }}</div>
                    <div class="mh-vis-stat-val">{{ t('home.mono.chapters.c2Stat1Val') }}</div>
                  </div>
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c2Stat2Label') }}</div>
                    <div class="mh-vis-stat-val mh-vis-stat-ok">{{ t('home.mono.chapters.c2Stat2Val') }}</div>
                  </div>
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c2Stat3Label') }}</div>
                    <div class="mh-vis-stat-val">{{ t('home.mono.chapters.c2Stat3Val') }}</div>
                  </div>
                </div>
              </div>

              <!-- Chapter 2: IQ Gallery -->
              <div v-else-if="activeChapter === 2" key="ch-2" class="mh-vis-card">
                <div class="mb-4 flex items-center justify-between gap-3">
                  <span class="text-[14.5px] font-semibold text-[var(--mh-ink)]">{{ t('home.mono.chapters.c3PanelTitle') }}</span>
                  <span class="mh-tag mh-tag-ok font-mono">{{ t('home.mono.chapters.c3PanelBadge') }}</span>
                </div>
                <div class="divide-y divide-[var(--mh-line)] text-[13.5px]">
                  <div class="flex items-center justify-between gap-4 py-3">
                    <span>{{ t('home.mono.chapters.c3Row1Label') }}</span>
                    <strong class="font-mono">96.8 / 100</strong>
                  </div>
                  <div class="flex items-center justify-between gap-4 py-3">
                    <span>{{ t('home.mono.chapters.c3Row2Label') }}</span>
                    <strong class="font-mono">95.4 / 100</strong>
                  </div>
                  <div class="flex items-center justify-between gap-4 py-3">
                    <span>{{ t('home.mono.chapters.c3Row3Label') }}</span>
                    <strong class="font-mono">92.6 / 100</strong>
                  </div>
                </div>
                <div class="mh-vis-stats">
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c3Stat1Label') }}</div>
                    <div class="mh-vis-stat-val">{{ t('home.mono.chapters.c3Stat1Val') }}</div>
                  </div>
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c3Stat2Label') }}</div>
                    <div class="mh-vis-stat-val mh-vis-stat-ok">{{ t('home.mono.chapters.c3Stat2Val') }}</div>
                  </div>
                  <div>
                    <div class="mh-vis-stat-label">{{ t('home.mono.chapters.c3Stat3Label') }}</div>
                    <div class="mh-vis-stat-val">{{ t('home.mono.chapters.c3Stat3Val') }}</div>
                  </div>
                </div>
              </div>

              <!-- Chapter 3: 4D Token Ledger -->
              <div v-else key="ch-3" class="mh-vis-card">
                <div class="mb-4 flex items-center justify-between gap-3">
                  <span class="text-[14.5px] font-semibold text-[var(--mh-ink)]">{{ t('home.mono.chapters.c4PanelTitle') }}</span>
                  <span class="mh-tag font-mono">req_8f92c1</span>
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <div class="rounded-md border border-[var(--mh-line)] bg-[var(--mh-subtle)] p-3.5">
                    <div class="text-xs text-[var(--mh-ink-3)]">Input Tokens</div>
                    <div class="mt-1 font-mono text-lg font-semibold">4,280</div>
                  </div>
                  <div class="rounded-md border border-[var(--mh-line)] bg-[var(--mh-subtle)] p-3.5">
                    <div class="text-xs text-[var(--mh-ink-3)]">Cache Read</div>
                    <div class="mt-1 font-mono text-lg font-semibold">94,120</div>
                  </div>
                  <div class="rounded-md border border-[var(--mh-line)] bg-[var(--mh-subtle)] p-3.5">
                    <div class="text-xs text-[var(--mh-ink-3)]">Output Tokens</div>
                    <div class="mt-1 font-mono text-lg font-semibold">1,640</div>
                  </div>
                  <div class="rounded-md border border-[var(--mh-line)] bg-[var(--mh-subtle)] p-3.5">
                    <div class="text-xs text-[var(--mh-ink-3)]">{{ t('home.mono.chapters.c4CostLabel') }}</div>
                    <div class="mt-1 font-mono text-lg font-semibold">$0.0412</div>
                  </div>
                </div>
                <div class="mt-4 border-t border-[var(--mh-line)] pt-3.5 font-mono text-xs text-[var(--mh-ink-3)]">
                  {{ t('home.mono.chapters.c4FooterMeta') }}
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- ACT 4: FULL-BLEED DEVELOPER INTEGRATION BAND -->
      <section id="integrate" class="mh-dev-band">
        <div v-reveal class="mh-fluid mh-dev-grid">
          <div>
            <div class="mh-sec-label">{{ t('home.mono.integrate.label') }}</div>
            <h2 class="mh-sec-h2 whitespace-pre-line">{{ t('home.mono.integrate.title') }}</h2>
            <p class="mh-sec-p mt-4">{{ t('home.mono.integrate.desc') }}</p>

            <div class="mt-6 inline-flex max-w-full items-center gap-2.5 rounded-md border border-[var(--mh-line)] bg-[var(--mh-surface)] px-3.5 py-2 font-mono text-xs sm:text-[13px]">
              <span class="shrink-0 text-[var(--mh-ink-3)]">{{ t('home.mono.integrate.baseUrlLabel') }}</span>
              <span class="truncate font-medium text-[var(--mh-ink)]">{{ baseUrl }}</span>
            </div>

            <div class="mt-5 flex flex-wrap gap-2">
              <span class="mh-tag font-mono">{{ t('home.mono.integrate.tag1') }}</span>
              <span class="mh-tag font-mono">{{ t('home.mono.integrate.tag2') }}</span>
              <span class="mh-tag font-mono">{{ t('home.mono.integrate.tag3') }}</span>
            </div>
          </div>

          <div class="terminal-container mh-code-shell">
            <div class="mh-code-bar">
              <div class="flex gap-1">
                <button
                  v-for="tab in codeTabs"
                  :key="tab.key"
                  type="button"
                  class="mh-code-tab"
                  :class="{ active: activeCodeTab === tab.key }"
                  @click="activeCodeTab = tab.key"
                >
                  {{ tab.label }}
                </button>
              </div>
              <button type="button" class="mh-code-tab" @click="copyActiveSnippet">
                {{ copied ? t('home.star.connect.copied') : t('home.star.connect.copy') }}
              </button>
            </div>
            <pre class="mh-code-body"><code><span v-for="(line, i) in currentSnippetLines" :key="`${activeCodeTab}-${i}`" :class="line.cls">{{ line.text }}
</span></code></pre>
          </div>
        </div>
      </section>

      <!-- ACT 5: FULL-WIDTH 4-COLUMN ECOSYSTEM RAIL -->
      <section id="ecosystem" class="mh-section">
        <div class="mh-fluid">
          <div v-reveal class="mh-sec-head-split">
            <div>
              <div class="mh-sec-label">{{ t('home.mono.ecosystem.label') }}</div>
              <h2 class="mh-sec-h2">{{ t('home.mono.ecosystem.title') }}</h2>
            </div>
            <p class="mh-sec-p">{{ t('home.mono.ecosystem.desc') }}</p>
          </div>

          <div v-reveal class="mh-eco-rail">
            <div v-for="item in ecosystemItems" :key="item.key" class="mh-eco-item">
              <div>
                <span class="font-mono text-xs text-[var(--mh-ink-3)]">{{ item.num }}</span>
                <h3 class="mt-4 text-[17px] font-semibold tracking-tight text-[var(--mh-ink)]">{{ item.title }}</h3>
                <p class="mt-2.5 text-sm leading-[1.75] text-[var(--mh-ink-2)]">{{ item.desc }}</p>
              </div>
              <router-link :to="item.to" class="mh-eco-arrow">
                <span>{{ item.action }}</span>
                <span aria-hidden="true">→</span>
              </router-link>
            </div>
          </div>
        </div>
      </section>

      <!-- ACT 6: SEAMLESS THEME-ADAPTIVE CLOSING BAND -->
      <section class="mh-closing-shell">
        <div v-reveal class="mh-closing-box">
          <div>
            <div class="font-mono text-xs tracking-[0.06em] text-[var(--mh-ink-3)]">
              {{ t('home.mono.closing.label') }}
            </div>
            <h2 class="mt-3.5 whitespace-pre-line text-3xl font-semibold leading-[1.15] tracking-[-0.03em] text-[var(--mh-ink)] md:text-5xl">
              {{ t('home.mono.closing.title') }}
            </h2>
          </div>
          <div class="flex flex-wrap gap-3">
            <router-link :to="ctaTarget" class="mh-btn mh-btn-primary mh-btn-lg">
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.mono.closing.primaryCta') }}
              <Icon name="arrowRight" size="sm" />
            </router-link>
            <router-link
              v-if="showModelPlazaEntry"
              to="/model-plaza"
              class="mh-btn mh-btn-outline mh-btn-lg"
            >
              {{ t('nav.modelPlaza') }}
            </router-link>
            <a
              v-else-if="docUrl"
              :href="docUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="mh-btn mh-btn-outline mh-btn-lg"
            >
              {{ t('home.docs') }}
            </a>
          </div>
        </div>
      </section>
    </main>

    <!-- Footer -->
    <footer class="mh-footer">
      <div class="mh-fluid flex flex-col items-center justify-between gap-4 sm:flex-row">
        <div class="flex items-center gap-2.5 text-sm font-semibold text-[var(--mh-ink)]">
          <img :src="siteLogo || '/logo.svg'" alt="" class="h-6 w-6 shrink-0 object-contain" />
          <span>{{ siteName }}</span>
        </div>
        <div class="flex flex-wrap items-center justify-center gap-6 text-[13px] text-[var(--mh-ink-3)]">
          <a href="#chapters" class="hover:text-[var(--mh-ink)]" @click.prevent="scrollToSection('chapters')">{{ t('home.mono.nav.architecture') }}</a>
          <a href="#integrate" class="hover:text-[var(--mh-ink)]" @click.prevent="scrollToSection('integrate')">{{ t('home.mono.nav.integrate') }}</a>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="hover:text-[var(--mh-ink)]">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer" class="hover:text-[var(--mh-ink)]">GitHub</a>
        </div>
        <p class="font-mono text-xs text-[var(--mh-ink-3)]">
          &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
        </p>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, type Directive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import RidgeLandscape from '@/components/home/RidgeLandscape.vue'
import DayNightSky from '@/components/common/DayNightSky.vue'
import { useTheme } from '@/composables/useTheme'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()
const { isDark: landingDark, toggleTheme: toggleLandingTheme } = useTheme()

// Public site settings
const siteName = computed(() => appStore.cachedPublicSettings?.site_name === 'Sub2API'
  ? appStore.siteName
  : appStore.cachedPublicSettings?.site_name || appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'AI API Gateway Platform')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const githubUrl = 'https://github.com/Wei-Shaw/sub2api'

// Auth state
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value)
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))
const canRegister = computed(() => appStore.cachedPublicSettings?.registration_enabled && !appStore.cachedPublicSettings?.backend_mode_enabled)
const ctaTarget = computed(() => {
  if (isAuthenticated.value) return dashboardPath.value
  return canRegister.value ? '/register' : '/login'
})
const userInitial = computed(() => {
  const user = authStore.user
  if (!user || !user.email) return ''
  return user.email.charAt(0).toUpperCase()
})

const currentYear = computed(() => new Date().getFullYear())
const menuOpen = ref(false)
const header = ref<HTMLElement>()
const menuButton = ref<HTMLButtonElement>()

function closeMenu() {
  if (!menuOpen.value) return
  menuOpen.value = false
  menuButton.value?.focus()
}

function dismissMenu(event: Event) {
  if (menuOpen.value && !header.value?.contains(event.target as Node)) menuOpen.value = false
}
const reducedMotion = ref(false)
let motionMediaQuery: MediaQueryList | null = null
const onMotionChange = (event: MediaQueryListEvent) => {
  reducedMotion.value = event.matches
}

onMounted(() => {
  document.addEventListener('pointerdown', dismissMenu)
  document.addEventListener('focusin', dismissMenu)
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    motionMediaQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    reducedMotion.value = Boolean(motionMediaQuery?.matches)
    if (typeof motionMediaQuery?.addEventListener === 'function') {
      motionMediaQuery.addEventListener('change', onMotionChange)
    }
  }
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})

function scrollToSection(id: string) {
  menuOpen.value = false
  document.getElementById(id)?.scrollIntoView({ behavior: reducedMotion.value ? 'auto' : 'smooth' })
}

// Metrics strip
const metricItems = computed(() => [
  { key: 'm1', num: t('home.mono.metrics.m1Num'), label: t('home.mono.metrics.m1Label') },
  { key: 'm2', num: t('home.mono.metrics.m2Num'), label: t('home.mono.metrics.m2Label') },
  { key: 'm3', num: t('home.mono.metrics.m3Num'), label: t('home.mono.metrics.m3Label') },
  { key: 'm4', num: t('home.mono.metrics.m4Num'), label: t('home.mono.metrics.m4Label') }
])

// Interactive 4-chapter stage
const activeChapter = ref(0)
const chapters = computed(() => [
  { key: 'routing', num: '01', title: t('home.mono.chapters.c1Title'), desc: t('home.mono.chapters.c1Desc') },
  { key: 'cache', num: '02', title: t('home.mono.chapters.c2Title'), desc: t('home.mono.chapters.c2Desc') },
  { key: 'iq', num: '03', title: t('home.mono.chapters.c3Title'), desc: t('home.mono.chapters.c3Desc') },
  { key: 'ledger', num: '04', title: t('home.mono.chapters.c4Title'), desc: t('home.mono.chapters.c4Desc') }
])

// Integration code tabs
const baseUrl = typeof window !== 'undefined' ? window.location.origin : 'https://api.example.com'
const activeCodeTab = ref<'claude' | 'python' | 'curl'>('claude')
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const codeTabs = [
  { key: 'claude' as const, label: 'Claude Code' },
  { key: 'python' as const, label: 'Python SDK' },
  { key: 'curl' as const, label: 'cURL' }
]

const currentSnippetLines = computed(() => {
  if (activeCodeTab.value === 'claude') {
    return [
      { text: t('home.star.connect.ccComment'), cls: 'mh-c-dim' },
      { text: `export ANTHROPIC_BASE_URL="${baseUrl}"`, cls: 'mh-c-hi' },
      { text: 'export ANTHROPIC_AUTH_TOKEN="sk-..."', cls: 'mh-c-hi' },
      { text: '', cls: '' },
      { text: '$ claude', cls: '' },
      { text: `✓ Connected · ${siteName.value}`, cls: 'mh-c-ok' }
    ]
  }
  if (activeCodeTab.value === 'python') {
    return [
      { text: 'from openai import OpenAI', cls: '' },
      { text: '', cls: '' },
      { text: 'client = OpenAI(', cls: '' },
      { text: `    base_url="${baseUrl}/v1",`, cls: 'mh-c-hi' },
      { text: '    api_key="sk-...",', cls: 'mh-c-hi' },
      { text: ')', cls: '' },
      { text: 'resp = client.responses.create(model="gpt-5", input="Hello")', cls: '' },
      { text: 'print(resp.output_text)', cls: '' }
    ]
  }
  return [
    { text: `curl ${baseUrl}/v1/messages \\`, cls: 'mh-c-hi' },
    { text: '  -H "x-api-key: $API_KEY" \\', cls: '' },
    { text: '  -H "anthropic-version: 2023-06-01" \\', cls: '' },
    { text: '  -H "content-type: application/json" \\', cls: '' },
    { text: '  -d \'{"model":"claude-sonnet-4-5","max_tokens":512,"messages":[{"role":"user","content":"Hello"}]}\'', cls: '' }
  ]
})

function copyActiveSnippet() {
  const raw = currentSnippetLines.value.map((l) => l.text).join('\n')
  navigator.clipboard?.writeText(raw)
  copied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
  }, 1500)
}

// Ecosystem 4-column rail
const ecosystemItems = computed(() => [
  {
    key: 'status',
    num: '01',
    title: t('home.mono.ecosystem.e1Title'),
    desc: t('home.mono.ecosystem.e1Desc'),
    action: t('home.mono.ecosystem.e1Action'),
    to: isAuthenticated.value ? '/channel-status' : '/login'
  },
  {
    key: 'plaza',
    num: '02',
    title: t('home.mono.ecosystem.e2Title'),
    desc: t('home.mono.ecosystem.e2Desc'),
    action: t('home.mono.ecosystem.e2Action'),
    to: showModelPlazaEntry.value ? '/model-plaza' : '/login'
  },
  {
    key: 'workbench',
    num: '03',
    title: t('home.mono.ecosystem.e3Title'),
    desc: t('home.mono.ecosystem.e3Desc'),
    action: t('home.mono.ecosystem.e3Action'),
    to: ctaTarget.value
  },
  {
    key: 'affiliate',
    num: '04',
    title: t('home.mono.ecosystem.e4Title'),
    desc: t('home.mono.ecosystem.e4Desc'),
    action: t('home.mono.ecosystem.e4Action'),
    to: isAuthenticated.value ? '/affiliate' : '/login'
  }
])

// Scroll-reveal directive (SSR / jsdom safe)
const revealObservers = new WeakMap<HTMLElement, IntersectionObserver>()
const vReveal: Directive<HTMLElement> = {
  mounted(el) {
    if (typeof IntersectionObserver === 'undefined') return
    el.classList.add('mh-reveal')
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          el.classList.add('is-in')
          io.disconnect()
        }
      },
      { threshold: 0.01, rootMargin: '0px 0px 48px 0px' }
    )
    io.observe(el)
    revealObservers.set(el, io)
  },
  unmounted(el) {
    revealObservers.get(el)?.disconnect()
  }
}

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', dismissMenu)
  document.removeEventListener('focusin', dismissMenu)
  if (copyTimer) clearTimeout(copyTimer)
  if (motionMediaQuery && typeof motionMediaQuery.removeEventListener === 'function') {
    motionMediaQuery.removeEventListener('change', onMotionChange)
  }
})
</script>

<style scoped>
.mono-home {
  --mh-bg: #ffffff;
  --mh-subtle: #f7f7f9;
  --mh-muted: #efefef;
  --mh-surface: #ffffff;
  --mh-glass: rgba(255, 255, 255, 0.86);
  --mh-ink: #0e0e11;
  --mh-ink-2: #52525b;
  --mh-ink-3: #697074;
  --mh-line: #e7e7ec;
  --mh-line-strong: #d2d2da;
  --mh-hover: rgba(14, 14, 17, 0.045);
  --mh-btn-bg: #111416;
  --mh-btn-hover: #303639;
  --mh-btn-fg: #ffffff;
  --mh-ok: #15803d;
  --mh-ok-bg: rgba(21, 128, 61, 0.09);
  --mh-gutter: clamp(20px, 6vw, 100px);
  background: var(--mh-bg);
  color: var(--mh-ink);
  color-scheme: light;
}

.mono-home.dark {
  --mh-bg: #1b2028;
  --mh-subtle: #222933;
  --mh-muted: #29323f;
  --mh-surface: #2a323d;
  --mh-glass: rgba(26, 32, 41, 0.92);
  --mh-ink: #f5f7fa;
  --mh-ink-2: #ced6e1;
  --mh-ink-3: #a4abac;
  --mh-line: rgba(210, 222, 244, 0.14);
  --mh-line-strong: rgba(210, 222, 244, 0.28);
  --mh-hover: rgba(255, 255, 255, 0.065);
  --mh-btn-bg: #f5f6f6;
  --mh-btn-hover: #dedfdf;
  --mh-btn-fg: #111416;
  --mh-ok: #4ade80;
  --mh-ok-bg: rgba(74, 222, 128, 0.14);
  color-scheme: dark;
}

.mono-home :is(a, button):focus-visible {
  outline: 2px solid var(--mh-ink);
  outline-offset: 2px;
}

.mono-home :is(a, button):focus:not(:focus-visible) {
  outline: none;
}

.mh-fluid {
  width: 100%;
  max-width: 1560px;
  margin: 0 auto;
  padding-left: var(--mh-gutter);
  padding-right: var(--mh-gutter);
}

/* Header */
.mh-header {
  background: var(--mh-glass);
  backdrop-filter: blur(18px);
  border-bottom: 1px solid var(--mh-line);
}

.mh-menu-link {
  padding: 6px 13px;
  border-radius: 6px;
  font-size: 13.5px;
  color: var(--mh-ink-2);
  transition: color 150ms ease, background-color 150ms ease;
}

.mh-menu-link:hover {
  color: var(--mh-ink);
  background: var(--mh-hover);
}

.mh-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 34px;
  width: 34px;
  border-radius: 6px;
  color: var(--mh-ink-2);
  transition: color 150ms ease, background-color 150ms ease;
}

@media (max-width: 1023px) {
  .mh-links {
    position: absolute;
    top: 100%;
    inset-inline: 0;
    padding: 12px var(--mh-gutter);
    flex-direction: column;
    align-items: stretch;
    background: var(--mh-bg);
    border-block: 1px solid var(--mh-line);
    box-shadow: 0 16px 20px rgb(0 0 0 / 5%);
  }
  .mh-links .mh-menu-link { padding: 12px 0; font-size: 15px; }
}

@media (max-width: 540px) {
  .mh-header .mh-register { display: none; }
  .mh-header .mh-btn-ghost { background: var(--mh-btn-bg); color: var(--mh-btn-fg); }
}

.mh-icon-btn:hover {
  color: var(--mh-ink);
  background: var(--mh-hover);
}

/* Buttons */
.mh-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border-radius: 9px;
  font-size: 14px;
  font-weight: 500;
  letter-spacing: -0.01em;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease, transform 150ms ease;
}

.mh-btn:active {
  transform: scale(0.985);
}

.mh-btn-primary {
  background: var(--mh-btn-bg);
  color: var(--mh-btn-fg);
}

.mh-btn-primary:hover {
  background: var(--mh-btn-hover);
}

.mh-btn-outline {
  background: var(--mh-surface);
  color: var(--mh-ink);
  border: 1px solid var(--mh-line-strong);
}

.mh-btn-outline:hover {
  background: var(--mh-subtle);
}

.mh-btn-ghost {
  color: var(--mh-ink-2);
}

.mh-btn-ghost:hover {
  color: var(--mh-ink);
  background: var(--mh-hover);
}

.mh-btn-sm {
  padding: 7px 13px;
  font-size: 13px;
}

.mh-btn-lg {
  padding: 12px 24px;
  font-size: 14.5px;
}

.mh-hero {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: grid;
  align-items: center;
  min-height: clamp(570px, 46vw, 760px);
  padding: 84px 0;
  background: #fafafa;
}

.mh-landscape {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: -1;
}

.mono-home.dark .mh-hero {
  background: linear-gradient(150deg, #202631, #303946 68%, #535f6f);
}

@media (min-width: 761px) {
  .mh-landscape {
    mask-image: linear-gradient(109deg, transparent 32%, rgb(0 0 0 / 8%) 40%, rgb(0 0 0 / 92%) 59%, #000 67%);
  }
}

.mh-eyebrow {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--mh-ink-2);
  font: 11px/1.4 theme('fontFamily.mono');
  letter-spacing: .12em;
}

.mh-eyebrow::before {
  content: '';
  height: 7px;
  width: 7px;
  border-radius: 50%;
  background: #149c7c;
  box-shadow: 0 0 0 4px #149c7c1c;
}

.mh-hero-h1 {
  font-size: clamp(40px, 4.65vw, 78px);
  font-weight: 700;
  white-space: pre-line;
  letter-spacing: -.035em;
  word-spacing: .035em;
  line-height: 1.16;
  margin: 24px 0 20px;
}

.mh-hero-desc {
  font-size: clamp(16px, 1.2vw, 18px);
  line-height: 1.85;
  max-width: min(40vw, 510px);
  color: var(--mh-ink-2);
}

.mh-rail-section {
  border-block: 1px solid var(--mh-line);
}

.mh-rail-grid-4 {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  padding-block: 38px;
}

.mh-rail-cell {
  padding-inline: 2.5vw;
  border-left: 1px solid var(--mh-line);
}
.mh-rail-cell:first-child { padding-left: 0; border: 0; }
.mh-rail-cell:last-child { padding-right: 0; }

.mh-rail-num {
  font-size: clamp(18px, 1.5vw, 24px);
  font-weight: 600;
  letter-spacing: -.035em;
  line-height: 1.25;
  margin-bottom: 9px;
}

.mh-rail-label {
  font-size: 14px;
  color: var(--mh-ink-2);
  line-height: 1.65;
}

/* Sections */
.mh-section {
  padding: 112px 0;
}

.mh-sec-head-split {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 36px;
  flex-wrap: wrap;
  margin-bottom: 52px;
}

.mh-sec-label {
  font-family: theme('fontFamily.mono');
  font-size: 12px;
  color: var(--mh-ink-3);
  letter-spacing: 0.04em;
  margin-bottom: 12px;
}

.mh-sec-h2 {
  font-size: clamp(28px, 3.2vw, 42px);
  font-weight: 600;
  letter-spacing: -0.03em;
  line-height: 1.18;
}

.mh-sec-p {
  font-size: 15.5px;
  color: var(--mh-ink-2);
  line-height: 1.8;
  max-width: 460px;
}

/* Interactive 4-Chapter Stage */
.mh-chapters {
  display: grid;
  grid-template-columns: 0.85fr 1.15fr;
  border: 1px solid var(--mh-line);
  border-radius: 10px;
  overflow: hidden;
  background: var(--mh-surface);
}

.mh-chapter-list {
  border-right: 1px solid var(--mh-line);
  display: flex;
  flex-direction: column;
}

.mh-chapter-btn {
  text-align: left;
  padding: 26px 28px;
  border-bottom: 1px solid var(--mh-line);
  position: relative;
  transition: background-color 150ms ease;
  flex: 1;
}

.mh-chapter-btn:last-child {
  border-bottom: none;
}

.mh-chapter-btn::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 2.5px;
  background: var(--mh-ink);
  transform: scaleY(0);
  transform-origin: top;
  transition: transform 240ms cubic-bezier(0.16, 1, 0.3, 1);
}

.mh-chapter-btn:hover {
  background: var(--mh-hover);
}

.mh-chapter-btn.active {
  background: var(--mh-subtle);
}

.mh-chapter-btn.active::before {
  transform: scaleY(1);
}

.mh-chapter-desc {
  font-size: 14px;
  color: var(--mh-ink-2);
  line-height: 1.75;
  max-height: 0;
  opacity: 0;
  overflow: hidden;
  margin-left: 30px;
  transition: max-height 280ms cubic-bezier(0.16, 1, 0.3, 1), opacity 220ms ease, margin-top 220ms ease;
}

.mh-chapter-btn.active .mh-chapter-desc {
  max-height: 120px;
  opacity: 1;
  margin-top: 10px;
}

.mh-chapter-stage {
  background: var(--mh-subtle);
  padding: clamp(24px, 4vw, 52px);
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 410px;
}

.mh-vis-card {
  width: 100%;
  max-width: 560px;
  background: var(--mh-surface);
  border: 1px solid var(--mh-line);
  border-radius: 8px;
  padding: 28px 30px;
  box-shadow: 0 1px 2px rgba(14, 14, 17, 0.04);
}

.mh-vis-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-top: 24px;
  padding-top: 18px;
  border-top: 1px solid var(--mh-line);
}

.mh-vis-stat-label {
  font-size: 11.5px;
  color: var(--mh-ink-3);
}

.mh-vis-stat-val {
  margin-top: 4px;
  font-family: theme('fontFamily.mono');
  font-size: 13.5px;
  font-weight: 600;
  color: var(--mh-ink);
}

.mh-vis-stat-ok {
  color: var(--mh-ok);
}

.mh-meter-track {
  height: 6px;
  border-radius: 3px;
  background: var(--mh-muted);
  overflow: hidden;
}

.mh-meter-fill {
  height: 100%;
  border-radius: 3px;
  background: var(--mh-ink);
}

.mh-tag {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  border: 1px solid var(--mh-line);
  background: var(--mh-subtle);
  color: var(--mh-ink-2);
}

.mh-tag-ok {
  border-color: transparent;
  background: var(--mh-ok-bg);
  color: var(--mh-ok);
}

/* Developer Integration Band */
.mh-dev-band {
  background: var(--mh-subtle);
  border-top: 1px solid var(--mh-line);
  border-bottom: 1px solid var(--mh-line);
  padding: 108px 0;
}

.mh-dev-grid {
  display: grid;
  grid-template-columns: 0.85fr 1.15fr;
  gap: 56px;
  align-items: center;
}

.mh-code-shell {
  border-radius: 8px;
  overflow: hidden;
  background: #0c0c0f;
  color: #e8e8ee;
  border: 1px solid var(--mh-line-strong);
}

.mh-code-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.mh-code-tab {
  padding: 5px 11px;
  border-radius: 4px;
  font-family: theme('fontFamily.mono');
  font-size: 12px;
  color: #8c8c96;
  transition: color 140ms ease, background-color 140ms ease;
}

.mh-code-tab:hover {
  color: #ffffff;
}

.mh-code-tab.active {
  background: rgba(255, 255, 255, 0.12);
  color: #ffffff;
}

.mh-code-body {
  padding: 28px;
  font-family: theme('fontFamily.mono');
  font-size: 13px;
  line-height: 1.9;
  overflow-x: auto;
  min-height: 224px;
}

.mh-c-dim {
  color: #6e6e78;
}

.mh-c-hi {
  color: #ffffff;
}

.mh-c-ok {
  color: #4ade80;
}

/* Ecosystem 4-Column Rail */
.mh-eco-rail {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  border: 1px solid var(--mh-line);
  border-radius: 10px;
  overflow: hidden;
}

.mh-eco-item {
  padding: 34px 30px;
  border-right: 1px solid var(--mh-line);
  background: var(--mh-surface);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 26px;
  transition: background-color 150ms ease;
}

.mh-eco-item:last-child {
  border-right: none;
}

.mh-eco-item:hover {
  background: var(--mh-subtle);
}

.mh-eco-arrow {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 500;
  color: var(--mh-ink-2);
  transition: color 150ms ease, gap 150ms ease;
}

.mh-eco-item:hover .mh-eco-arrow {
  color: var(--mh-ink);
  gap: 10px;
}

/* Seamless Closing Band */
.mh-closing-shell {
  background: var(--mh-subtle);
  border-top: 1px solid var(--mh-line);
}

.mh-closing-box {
  max-width: 1560px;
  margin: 0 auto;
  padding: clamp(68px, 7.5vw, 112px) var(--mh-gutter);
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 36px;
  flex-wrap: wrap;
}

.mh-footer {
  border-top: 1px solid var(--mh-line);
  padding: 34px 0;
}

/* Scroll Reveal */
.mh-reveal {
  opacity: 0;
  transform: translateY(10px);
  transition: opacity 380ms cubic-bezier(0.16, 1, 0.3, 1), transform 380ms cubic-bezier(0.16, 1, 0.3, 1);
}

.mh-reveal.is-in {
  opacity: 1;
  transform: translateY(0);
}

.mh-section, .mh-dev-band { scroll-margin-top: 64px; }
.mh-dev-grid > *, .mh-chapters > * { min-width: 0; }

@media (max-width: 1080px) {
  .mh-chapters, .mh-dev-grid { grid-template-columns: minmax(0, 1fr); }
  .mh-rail-grid-4, .mh-eco-rail { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .mh-chapter-list { border-right: 0; border-bottom: 1px solid var(--mh-line); }
  .mh-rail-grid-4 { row-gap: 28px; }
  .mh-rail-cell:nth-child(odd) { border-left: 0; padding-left: 0; }
  .mh-hero-h1 { font-size: 5.35vw; }
  .mh-hero-desc { max-width: 44vw; }
  .mh-landscape { width: 112%; max-width: none; --sky-x: 65%; }
}

@media (max-width: 760px) {
  .mh-hero {
    align-items: start;
    min-height: auto;
    --landscape-height: clamp(230px, 57vw, 335px);
    padding: 56px 0 var(--landscape-height);
  }
  .mh-hero-h1 { font-size: clamp(32px, 8.7vw, 52px); margin: 20px 0 16px; }
  .mh-hero-desc { max-width: 32rem; font-size: 15px; }
  .mh-landscape {
    inset: auto 0 0 auto;
    width: 136%;
    height: var(--landscape-height);
    --sky-fade: linear-gradient(transparent, #000 22%);
    --sky-size: clamp(42px, 10vw, 58px);
    --sky-y: 27%;
  }
  .mh-btn-lg { padding: 11px 13px; font-size: 14px; }
  .mh-rail-grid-4 { padding-block: 26px; }
  .mh-rail-cell { padding-inline: 16px 0; }
  .mh-rail-cell:nth-child(odd) { padding-right: 12px; }
  .mh-rail-label { font-size: 13px; }
  .mh-eco-rail { grid-template-columns: 1fr; }
  .mh-eco-item { padding: 24px; border-right: none; border-bottom: 1px solid var(--mh-line); }
  .mh-section, .mh-dev-band { padding: 64px 0; }
  .mh-sec-head-split { gap: 14px; margin-bottom: 28px; }
  .mh-chapter-btn { padding: 20px 16px; }
  .mh-chapter-stage { padding: 12px; min-height: 320px; }
  .mh-vis-card { padding: 15px; }
  .mh-code-bar { padding: 8px 4px; flex-wrap: wrap; }
  .mh-code-tab { padding: 7px 6px; }
  .mh-code-body { padding: 20px 14px; font-size: 12px; }
}

@media (prefers-reduced-motion: reduce) {
  .mh-reveal {
    opacity: 1;
    transform: none;
    transition: none;
  }
}
</style>
