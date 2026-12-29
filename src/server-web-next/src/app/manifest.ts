import type { MetadataRoute } from 'next';

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: 'r2f2',
    short_name: 'r2f2',
    description: 'r2f2',
    start_url: '/',
    scope: '/',
    display: 'standalone',
    background_color: '#0e0b09',
    theme_color: '#0e0b09',
    icons: [
      {
        src: '/apple-icon',
        sizes: '180x180',
        type: 'image/png',
      },
      {
        src: '/icon.svg',
        sizes: 'any',
        type: 'image/svg+xml',
      },
    ],
  };
}
