import type { Metadata, Viewport } from 'next';
import Image from 'next/image';
import Link from 'next/link';
import { AccountNav } from '@/components/account-nav';
import { AdminNavLink } from '@/components/admin-nav-link';
import { LanguageSwitcher } from '@/components/language-switcher';
import { LocaleProvider } from '@/components/locale-provider';
import { NavLink } from '@/components/nav-link';
import { SiteChrome } from '@/components/site-chrome';
import { siteDictionary, siteLocale } from '@/lib/i18n-server';
import { itemDictionaries } from '@/lib/item-i18n';
import './globals.css';

export const viewport: Viewport = {
  themeColor: '#0e0b09',
  viewportFit: 'cover',
};

export async function generateMetadata(): Promise<Metadata> {
  const t = await siteDictionary();
  return {
    title: { default: 'r2f2', template: '%s · r2f2' },
    description: t.description,
    appleWebApp: {
      capable: true,
      statusBarStyle: 'black-translucent',
      title: 'r2f2',
    },
  };
}
export default async function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const locale = await siteLocale();
  const t = await siteDictionary();
  return (
    <html lang={locale}>
      <body>
        <LocaleProvider key={locale} locale={locale}>
          <SiteChrome
            header={
              <header>
                <div className="header-primary">
                  <Link className="brand" href="/">
                    <Image src="/icon.svg" alt="r2f2" width={34} height={34} priority />
                  </Link>
                  <nav className="site-nav" aria-label={t.primaryNavigation}>
                    <NavLink href="/items">{itemDictionaries[locale].items}</NavLink>
                    <AdminNavLink />
                  </nav>
                </div>
                <div className="header-actions">
                  <LanguageSwitcher />
                  <AccountNav />
                </div>
              </header>
            }
          >
            {children}
          </SiteChrome>
        </LocaleProvider>
      </body>
    </html>
  );
}
