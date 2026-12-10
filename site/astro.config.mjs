import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

// In CI, GITHUB_REPOSITORY is "owner/repo" -> https://owner.github.io/repo/
const [owner, repo] = (process.env.GITHUB_REPOSITORY ?? '1funct0ry/foundry').split('/');

export default defineConfig({
  site: process.env.SITE_URL ?? `https://${owner}.github.io`,
  base: process.env.SITE_BASE ?? `/${repo}`,
  trailingSlash: 'always',
  build: { format: 'directory' },
  vite: { plugins: [tailwindcss()] },
  markdown: {
    smartypants: false,
    syntaxHighlight: 'shiki',
    shikiConfig: {
      themes: { light: 'one-light', dark: 'one-dark-pro' },
      defaultColor: false,
    },
  },
});
