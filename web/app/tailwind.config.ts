import type { Config } from 'tailwindcss'
import animate from 'tailwindcss-animate'

// Colors reference the CSS variables defined in src/styles/index.css
// (mirror of web/design/shadcn-theme.css). Source of truth: design-tokens.json.
export default {
  darkMode: ['class'],
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        background: 'var(--background)',
        foreground: 'var(--foreground)',
        card: { DEFAULT: 'var(--card)', foreground: 'var(--card-foreground)' },
        popover: { DEFAULT: 'var(--popover)', foreground: 'var(--popover-foreground)' },
        primary: { DEFAULT: 'var(--primary)', foreground: 'var(--primary-foreground)' },
        secondary: { DEFAULT: 'var(--secondary)', foreground: 'var(--secondary-foreground)' },
        muted: { DEFAULT: 'var(--muted)', foreground: 'var(--muted-foreground)' },
        accent: { DEFAULT: 'var(--accent)', foreground: 'var(--accent-foreground)' },
        destructive: { DEFAULT: 'var(--destructive)', foreground: 'var(--destructive-foreground)' },
        border: 'var(--border)',
        input: 'var(--input)',
        ring: 'var(--ring)',
        status: {
          running: 'var(--status-running)',
          lagging: 'var(--status-lagging)',
          error: 'var(--status-error)',
          paused: 'var(--status-paused)',
          starting: 'var(--status-starting)',
        },
        metric: {
          in: 'var(--metric-in)',
          out: 'var(--metric-out)',
          lag: 'var(--metric-lag)',
          err: 'var(--metric-err)',
        },
        sidebar: {
          DEFAULT: 'var(--sidebar)',
          foreground: 'var(--sidebar-foreground)',
          accent: 'var(--sidebar-accent)',
          'accent-foreground': 'var(--sidebar-accent-foreground)',
          border: 'var(--sidebar-border)',
        },
      },
      borderRadius: {
        lg: 'var(--radius)',
        md: 'calc(var(--radius) - 2px)',
        sm: 'calc(var(--radius) - 4px)',
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'ui-monospace', 'monospace'],
      },
      keyframes: {
        pulse: {
          '0%,100%': { boxShadow: '0 0 0 0 currentColor', opacity: '1' },
          '50%': { boxShadow: '0 0 0 4px transparent', opacity: '0.55' },
        },
      },
      animation: {
        'status-pulse': 'pulse 1.6s cubic-bezier(0.2,0,0,1) infinite',
      },
    },
  },
  plugins: [animate],
} satisfies Config
