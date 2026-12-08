/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        // Functional Interactive Primary (refined cobalt blue for buttons, toggles, links, active states)
        primary: {
          50: '#eff6ff',
          100: '#dbeafe',
          200: '#bfdbfe',
          300: '#93c5fd',
          400: '#60a5fa',
          500: '#3b82f6',
          600: '#2563eb',
          700: '#1d4ed8',
          800: '#1e40af',
          900: '#1e3a8a',
          950: '#172554'
        },
        // Refined Indigo/Violet Secondary Accent
        accent: {
          50: '#f5f3ff',
          100: '#ede9fe',
          200: '#ddd6fe',
          300: '#c4b5fd',
          400: '#a78bfa',
          500: '#8b5cf6',
          600: '#7c3aed',
          700: '#6d28d9',
          800: '#5b21b6',
          900: '#4c1d95',
          950: '#2e1065'
        },
        // Architectural Neutral Surface Tokens (backwards-compatible token names)
        terra: {
          bg: '#ffffff',
          surface: '#f7f8fa',
          sunken: '#f1f3f6',
          elevated: '#ffffff',
          line: '#e4e7ee',
          ink: '#0f172a',
          muted: '#5b6475',
          amber: '#d97706'
        },
        // Comfortable Layered Graphite Dark Mode (clear elevation & crisp boundaries)
        dark: {
          50: '#f4f7fb',
          100: '#e7ecf4',
          200: '#cfd6e3',
          300: '#a9b4c7',
          400: '#7d89a0',
          500: '#4d5870',
          600: '#363f52',
          700: '#272e3c',
          800: '#1c212b',
          900: '#161a22',
          950: '#101319'
        }
      },
      opacity: {
        86: '0.86',
        88: '0.88'
      },
      fontFamily: {
        display: [
          'Inter',
          'PingFang SC',
          'HarmonyOS Sans SC',
          'Noto Sans SC',
          '-apple-system',
          'BlinkMacSystemFont',
          'Microsoft YaHei',
          'sans-serif'
        ],
        sans: [
          'Inter',
          'PingFang SC',
          'HarmonyOS Sans SC',
          'Noto Sans SC',
          '-apple-system',
          'BlinkMacSystemFont',
          'Segoe UI',
          'Microsoft YaHei',
          'sans-serif'
        ],
        mono: [
          'JetBrains Mono',
          'ui-monospace',
          'SFMono-Regular',
          'Menlo',
          'Monaco',
          'Consolas',
          'monospace'
        ]
      },
      boxShadow: {
        glass: '0 1px 2px rgba(14, 14, 17, 0.04)',
        'glass-sm': '0 1px 2px rgba(14, 14, 17, 0.03)',
        glow: '0 0 0 3px rgba(14, 14, 17, 0.08)',
        'glow-lg': '0 12px 32px -12px rgba(14, 14, 17, 0.14)',
        card: '0 1px 2px rgba(14, 14, 17, 0.04)',
        'card-hover': '0 10px 28px -12px rgba(14, 14, 17, 0.10), 0 1px 2px rgba(14, 14, 17, 0.04)',
        'inner-glow': 'inset 0 1px 0 rgba(255, 255, 255, 0.6)'
      },
      backgroundImage: {
        'gradient-radial': 'radial-gradient(var(--tw-gradient-stops))',
        'gradient-primary': 'linear-gradient(135deg, #2563eb 0%, #3b82f6 100%)',
        'gradient-dark': 'linear-gradient(180deg, #1c212b 0%, #101319 100%)',
        'gradient-glass':
          'linear-gradient(180deg, rgba(255,255,255,0.92) 0%, rgba(247,248,250,0.86) 100%)',
        'mesh-gradient':
          'linear-gradient(180deg, #ffffff 0%, #f7f8fa 100%)'
      },
      animation: {
        'fade-in': 'fadeIn 0.3s ease-out',
        'slide-up': 'slideUp 0.3s ease-out',
        'slide-down': 'slideDown 0.3s ease-out',
        'slide-in-right': 'slideInRight 0.3s ease-out',
        'scale-in': 'scaleIn 0.2s ease-out',
        'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        shimmer: 'shimmer 2s linear infinite',
        glow: 'glow 2s ease-in-out infinite alternate'
      },
      keyframes: {
        fadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' }
        },
        slideUp: {
          '0%': { opacity: '0', transform: 'translateY(10px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' }
        },
        slideDown: {
          '0%': { opacity: '0', transform: 'translateY(-10px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' }
        },
        slideInRight: {
          '0%': { opacity: '0', transform: 'translateX(20px)' },
          '100%': { opacity: '1', transform: 'translateX(0)' }
        },
        scaleIn: {
          '0%': { opacity: '0', transform: 'scale(0.96)' },
          '100%': { opacity: '1', transform: 'scale(1)' }
        },
        shimmer: {
          '0%': { backgroundPosition: '-200% 0' },
          '100%': { backgroundPosition: '200% 0' }
        },
        glow: {
          '0%': { boxShadow: '0 0 0 3px rgba(14, 14, 17, 0.08)' },
          '100%': { boxShadow: '0 0 0 5px rgba(14, 14, 17, 0.14)' }
        }
      },
      backdropBlur: {
        xs: '2px'
      },
      borderRadius: {
        '4xl': '1.25rem'
      }
    }
  },
  plugins: []
}
