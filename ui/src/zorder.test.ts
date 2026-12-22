import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// z-index de cada seletor no style.css
const css = readFileSync(new URL('./style.css', import.meta.url), 'utf8');
function z(sel: string): number {
  const m = css.match(new RegExp(`(^|\\n)${sel.replace('.', '\\.')}\\s*\\{[^}]*z-index:\\s*(\\d+)`));
  if (!m) throw new Error(`sem z-index: ${sel}`);
  return Number(m[2]);
}

describe('camadas', () => {
  it('a caixa de permissão de plugin fica acima de tudo que flutua', () => {
    // embaixo do mini-player, "Permitir" ficava coberto e não dava para clicar
    for (const s of ['.player', '.quicklook', '.plugin-panel']) expect(z('.plugin-consent')).toBeGreaterThan(z(s));
  });
});
