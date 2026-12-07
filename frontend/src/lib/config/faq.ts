export interface FaqItem {
  question: string;
  answer: string;
}

export const FAQ_ITEMS: FaqItem[] = [
  {
    question: 'Is ForgeLAB cloud-hosted?',
    answer:
      'No. This website is strictly a public marketing and documentation frontend. ForgeLAB does not host a public control plane, database, or container runtime. You clone the repository and run the full stack on infrastructure you own.',
  },
  {
    question: 'Where does ForgeLAB run?',
    answer:
      'ForgeLAB runs on your own computer (Windows, macOS, or Linux) or any self-managed server. You can launch the entire stack with Docker Compose or run the Go backend and Next.js frontend natively alongside PostgreSQL and Redis.',
  },
  {
    question: 'Do I need Docker?',
    answer:
      'Yes. Docker Engine (24+) and Docker Compose (v2+) are required to build container images, run isolated application containers, and manage backing infrastructure services.',
  },
  {
    question: 'Can I run it on a VPS?',
    answer:
      'Yes. You can deploy ForgeLAB on a Linux VPS, set APP_ENV=production with production security secrets and trusted proxies, and use the bundled Caddy reverse proxy to provision automatic HTTPS certificates for verified custom domains.',
  },
  {
    question: 'Where is my data stored?',
    answer:
      'All data stays on your own machine or server inside PostgreSQL (forgelab_pgdata), Redis (forgelab_redisdata), Docker build/source/Caddy volumes, and project-scoped persistent volumes. Nothing is transmitted to any hosted ForgeLAB cloud.',
  },
  {
    question: 'Does it support GitHub imports?',
    answer:
      'Yes. Inside your self-hosted instance, configuring a GitHub App or GitHub OAuth credentials in .env enables repository browsing, commit-SHA pinned imports, automatic recovery of interrupted imports, and HMAC-SHA256 push-to-deploy webhooks.',
  },
  {
    question: 'Can I deploy multiple services?',
    answer:
      'Yes. ForgeLAB parses compose.yaml and docker-compose.yml topologies or multi-service directories, builds deterministic DAG execution tiers, wires internal peer connection URLs, and tracks deployments, logs, and rollbacks independently per service.',
  },
  {
    question: 'Can I share deployed applications publicly?',
    answer:
      'Yes. Your self-hosted instance supports outbound public preview sharing via Cloudflare Quick Tunnels (trycloudflare.com, zero domain needed) or an optional self-hosted Yamux Public Gateway (cmd/gateway), in addition to verified custom domains via Caddy.',
  },
];
