/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        gray: {
          50: '#f7f8f8',
          100: '#eef0f0',
          200: '#e0e3e4',
          300: '#c8cdcf',
          400: '#90989b',
          500: '#667074',
          600: '#4c565b',
          700: '#353c40',
          800: '#24292c',
          900: '#161a1c',
          950: '#0c1012'
        },
        primary: {
          50: '#eef8f6',
          100: '#d6eeea',
          200: '#b1e1dc',
          300: '#74cdc1',
          400: '#42b5a7',
          500: '#128678',
          600: '#086b61',
          700: '#0b574f',
          800: '#104740',
          900: '#103d39',
          950: '#052623'
        },
        accent: {
          50: '#f2f5f6',
          100: '#e0e8eb',
          200: '#c6d4da',
          300: '#9fb6c1',
          400: '#7594a4',
          500: '#537585',
          600: '#425f6e',
          700: '#374f5c',
          800: '#30424d',
          900: '#2b3942',
          950: '#19252c'
        },
        terra: {
          bg: '#ffffff',
          surface: '#f6f7f7',
          sunken: '#eef0f0',
          elevated: '#ffffff',
          line: '#e0e3e4',
          ink: '#121618',
          muted: '#586266',
          amber: '#d97706'
        },
        dark: {
          50: '#f7f8f8',
          100: '#eceeee',
          200: '#d8dbdc',
          300: '#b5bcbe',
          400: '#949da0',
          500: '#646f73',
          600: '#41484b',
          700: '#303638',
          800: '#202426',
          900: '#171b1d',
          950: '#101315'
        }
      },
      opacity: {
        86: '0.86',
        88: '0.88'
      },
      fontFamily: {
        display: [
          'Instrument Sans',
          'PingFang SC',
          'HarmonyOS Sans SC',
          'Noto Sans SC',
          '-apple-system',
          'BlinkMacSystemFont',
          'Microsoft YaHei',
          'sans-serif'
        ],
        sans: [
          'Instrument Sans',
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
        'gradient-primary': 'linear-gradient(135deg, #22282a 0%, #101315 100%)',
        'gradient-dark': 'linear-gradient(180deg, #202426 0%, #101315 100%)',
        'gradient-glass':
          'linear-gradient(180deg, rgba(255,255,255,0.92) 0%, rgba(247,248,250,0.86) 100%)',
        'mesh-gradient':
          'linear-gradient(180deg, #ffffff 0%, #f6f7f7 100%)'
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
        md: '0.5rem',
        lg: '0.7rem',
        xl: '0.875rem',
        '2xl': '1rem',
        '4xl': '1.25rem'
      }
    }
  },
  plugins: []
}
