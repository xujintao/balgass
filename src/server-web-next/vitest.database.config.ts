import { defineConfig } from 'vitest/config';
export default defineConfig({
  test: {
    fileParallelism: false,
    include: [
      'tests/database.test.js',
      'tests/order-database.test.js',
      'tests/game-clusters-database.test.js',
    ],
  },
});
