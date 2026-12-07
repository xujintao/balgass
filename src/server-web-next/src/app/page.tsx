import Link from 'next/link';
import { siteDictionary } from '@/lib/i18n-server';
export default async function Home() {
  const t = await siteDictionary();
  const features = [
    { href: '/game', title: t.homeFeatureMapTitle, text: t.homeFeatureMapText, icon: <MapIcon /> },
    { href: '/items', title: t.homeFeatureItemsTitle, text: t.homeFeatureItemsText, icon: <SwordIcon /> },
    { href: '/game/accounts', title: t.homeFeatureAccountsTitle, text: t.homeFeatureAccountsText, icon: <ShieldIcon /> },
  ];
  return (
    <div className="home">
      <section className="hero">
        <span className="eyebrow">{t.homeEyebrow}</span>
        <h1>{t.homeTitle}</h1>
        <p>{t.homeText}</p>
        <div className="hero-actions">
          <Link className="button-link" href="/game">{t.homeCtaMap}</Link>
          <Link className="button-link button-secondary" href="/items">{t.homeCtaItems}</Link>
        </div>
      </section>
      <section className="features">
        {features.map((feature) => (
          <Link key={feature.href} className="feature" href={feature.href}>
            <span className="feature-icon">{feature.icon}</span>
            <h2>{feature.title}</h2>
            <p>{feature.text}</p>
          </Link>
        ))}
      </section>
    </div>
  );
}
function Icon({ children }: { children: React.ReactNode }) {
  return (
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      {children}
    </svg>
  );
}
function MapIcon() {
  return <Icon><path d="M9 4 3 6.5v13.5l6-2.5 6 2.5 6-2.5V4l-6 2.5z" /><path d="M9 4v13.5M15 6.5V20" /></Icon>;
}
function SwordIcon() {
  return <Icon><path d="M14.5 3H21v6.5L10 20.5 3.5 14z" /><path d="m6 17-3 3M8.5 12.5l3 3" /></Icon>;
}
function ShieldIcon() {
  return <Icon><path d="M12 3 4.5 6v5.5c0 4.5 3.2 8.2 7.5 9.5 4.3-1.3 7.5-5 7.5-9.5V6z" /><path d="m9 12 2 2 4-4" /></Icon>;
}
