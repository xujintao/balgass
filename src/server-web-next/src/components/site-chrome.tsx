'use client';

import { usePathname } from 'next/navigation';

export function SiteChrome({
  header,
  children,
}: {
  header: React.ReactNode;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  if (pathname === '/play') {
    return <>{children}</>;
  }
  return (
    <>
      {header}
      <main>{children}</main>
    </>
  );
}
