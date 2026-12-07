'use client';
import Link from 'next/link';
import { usePathname } from 'next/navigation';

// 主导航链接：当前路径位于该链接之下时标记 aria-current，用于高亮。
export function NavLink({ href, children }: { href: string; children: React.ReactNode }) {
  const pathname = usePathname();
  const active = pathname === href || pathname.startsWith(`${href}/`);
  return <Link href={href} aria-current={active ? 'page' : undefined}>{children}</Link>;
}
