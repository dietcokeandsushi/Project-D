// Runs every API test file in order against a running API.
// Start the seed and the API first; see README (หัวข้อ "ทดสอบ API").
import { spawnSync } from 'node:child_process';
import { readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const files = readdirSync(here).filter((name) => /^\d+.*\.mjs$/.test(name)).sort();

let failed = 0;
for (const file of files) {
  console.log(`\n=== ${file}`);
  const result = spawnSync(process.execPath, [join(here, file)], { stdio: 'inherit' });
  if (result.status !== 0) failed++;
}

console.log(failed === 0 ? '\nALL SUITES PASS' : `\n${failed} SUITE(S) FAILED`);
process.exit(failed === 0 ? 0 : 1);
