// @vitest-environment happy-dom
// regras de todos os plugins só de painel do catálogo (plugins/<nome> sem
// main.go): manifesto, arquivos, nada de rede ou eval, e o painel abre com a
// seleção
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { $, boot, find, root, scripts } from './load';

const generators = ['uuid', 'password', 'lorem']; // sem entrada: geram ao abrir
const randomOK = ['lorem']; // Math.random só como gerador padrão do lorem

export const panelPlugins = readdirSync(root, { withFileTypes: true })
  .filter((d) => d.isDirectory() && !d.name.startsWith('_') && d.name !== 'testplug' && d.name !== 'dist')
  .map((d) => d.name)
  .filter((n) => existsSync(resolve(root, n, 'panel', 'index.html')) && !existsSync(resolve(root, n, 'main.go')));

function toml(n: string) {
  const s = readFileSync(resolve(root, n, 'plugin.toml'), 'utf8');
  const get = (k: string) => s.match(new RegExp(`^${k} = "(.*)"$`, 'm'))?.[1] ?? '';
  return { s, get };
}

describe('plugins só de painel do catálogo', () => {
  it('a lista é lida do disco', () => {
    expect(Array.isArray(panelPlugins)).toBe(true);
  });

  for (const n of panelPlugins) {
    describe(n, () => {
      it('manifesto: versão, categoria, descrição curta e permissões', () => {
        const { s, get } = toml(n);
        expect(get('name')).toBe(n);
        expect(get('version')).toMatch(/^\d+\.\d+\.\d+$/);
        expect(get('category')).not.toBe('');
        expect([...get('description')].length).toBeGreaterThan(0);
        expect([...get('description')].length).toBeLessThanOrEqual(60);
        expect(s).toMatch(/^permissions = \["pane\.read", "ui\.panel", "pane\.write"\]$/m);
        expect(s).toMatch(/^entry = "panel\/index\.html"$/m);
      });

      it('arquivos do index.html existem e nenhum vem da rede', () => {
        const html = readFileSync(resolve(root, n, 'panel', 'index.html'), 'utf8');
        const refs = [...html.matchAll(/(?:src|href)="([^"]+)"/g)].map((m) => m[1]);
        expect(refs).toContain('glz.js');
        expect(refs).toContain('kit.js');
        expect(refs).toContain('kit.css');
        for (const r of refs) {
          expect(r).not.toMatch(/^[a-z]+:/i);
          if (r !== 'glz.js') expect(() => find(n, r)).not.toThrow();
        }
      });

      it('JS sem rede, sem eval e sem Math.random', () => {
        for (const s of scripts(n)) {
          const code = readFileSync(find(n, s), 'utf8');
          for (const bad of ['fetch(', 'XMLHttpRequest', 'WebSocket', 'EventSource', 'import(', 'eval(', 'new Function']) {
            expect(code.includes(bad), `${s}: ${bad}`).toBe(false);
          }
          if (!randomOK.includes(n)) expect(code.includes('Math.random'), `${s}: Math.random`).toBe(false);
        }
      });

      it('acessível: todo campo tem nome e o erro é anunciado', () => {
        boot(n, '');
        for (const e of Array.from(document.querySelectorAll('input, textarea, select'))) {
          const named = e.getAttribute('aria-label') || e.closest('label') || (e.id && document.querySelector(`label[for="${e.id}"]`));
          expect(named, `${n}: #${e.id || e.tagName} sem nome`).toBeTruthy();
        }
        const err = document.getElementById('err');
        if (err) expect(err.getAttribute('role'), `${n}: #err`).toBe('alert');
      });

      it('abre com a seleção (ou já gerando)', async () => {
        const { on } = boot(n, 'abc');
        on.open(null);
        if (generators.includes(n)) {
          await expect.poll(() => $('out').textContent).not.toBe('');
        } else {
          await expect.poll(() => $<HTMLTextAreaElement>('input').value).toBe('abc');
        }
      });
    });
  }
});
