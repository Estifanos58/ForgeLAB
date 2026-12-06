import { ImageResponse } from 'next/og';

export const alt =
  'ForgeLAB — Your deployment platform. Your infrastructure. Your rules.';
export const size = {
  width: 1200,
  height: 630,
};
export const contentType = 'image/png';

export default function OpenGraphImage() {
  return new ImageResponse(
    (
      <div
        style={{
          height: '100%',
          width: '100%',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'space-between',
          backgroundColor: '#06070a',
          backgroundImage:
            'radial-gradient(circle at 20% 15%, rgba(16, 185, 129, 0.18), transparent 45%), radial-gradient(circle at 85% 85%, rgba(56, 189, 248, 0.16), transparent 45%)',
          padding: '64px',
          color: '#fafafa',
          fontFamily: 'sans-serif',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <div
            style={{
              width: '44px',
              height: '44px',
              borderRadius: '12px',
              border: '1px solid rgba(52, 211, 153, 0.45)',
              backgroundColor: 'rgba(16, 185, 129, 0.12)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontSize: '22px',
              fontWeight: 700,
              color: '#34d399',
            }}
          >
            &gt;_
          </div>
          <div style={{ display: 'flex', fontSize: '28px', fontWeight: 700 }}>
            ForgeLAB
          </div>
          <div
            style={{
              marginLeft: '12px',
              padding: '6px 14px',
              borderRadius: '999px',
              border: '1px solid rgba(16, 185, 129, 0.35)',
              backgroundColor: 'rgba(16, 185, 129, 0.12)',
              color: '#6ee7b7',
              fontSize: '16px',
            }}
          >
            Self-Hosted Deployment Platform
          </div>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: '20px', maxWidth: '960px' }}>
          <div style={{ fontSize: '58px', fontWeight: 800, lineHeight: 1.08, letterSpacing: '-0.03em' }}>
            Your deployment platform. Your infrastructure. Your rules.
          </div>
          <div style={{ fontSize: '24px', color: '#a1a1aa', lineHeight: 1.4 }}>
            Clone ForgeLAB to run Docker-native builds, multi-service DAG orchestration, health-check gated releases, and automatic rollback on your own hardware.
          </div>
        </div>

        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            borderTop: '1px solid rgba(255,255,255,0.12)',
            paddingTop: '24px',
            fontSize: '18px',
            color: '#a1a1aa',
          }}
        >
          <span>Go Control Plane • PostgreSQL 16 • Redis 7 • Docker Engine</span>
          <span style={{ color: '#34d399' }}>github.com/Estifanos58/ForgeLAB</span>
        </div>
      </div>
    ),
    {
      ...size,
    }
  );
}
