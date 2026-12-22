// carrega o JS dos painéis do catálogo (plugins/<nome>/panel) nos testes:
// a lógica pura pelo global que o arquivo expõe, e o painel inteiro com um
// glz falso
import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { vi } from 'vitest';

export const root = resolve(__dirname, '../../../plugins');

// arquivo do painel, do kit ou da _lib (o build copia os dois para o painel)
export function find(plugin: string, file: string): string {
  for (const p of [resolve(root, plugin, 'panel', file), resolve(root, '_kit', file), resolve(root, '_lib', file)]) {
    if (existsSync(p)) return p;
  }
  throw new Error(`${plugin}: ${file} não existe`);
}

export function lib<T>(plugin: string, file: string, global: string, deps: string[] = []): T {
  const code = [...deps, file].map((f) => readFileSync(find(plugin, f), 'utf8')).join('\n;\n');
  return new Function(code + `\nreturn ${global};`)() as T;
}

// scripts do index.html na ordem, menos o glz.js (que é o terminal quem serve)
export function scripts(plugin: string): string[] {
  const html = readFileSync(resolve(root, plugin, 'panel', 'index.html'), 'utf8');
  return [...html.matchAll(/<script src="([^"]+)"><\/script>/g)].map((m) => m[1]).filter((s) => s !== 'glz.js');
}

export type Fake = ReturnType<typeof fakeGlz>;

export function fakeGlz(sel: string) {
  const on: Record<string, (d: unknown) => void> = {};
  const store: Record<string, unknown> = {};
  const glz = {
    on: (ev: string, fn: (d: unknown) => void) => { on[ev] = fn; },
    selection: vi.fn(() => Promise.resolve(sel)),
    call: vi.fn(() => Promise.resolve('')),
    storage: {
      get: vi.fn((k: string) => Promise.resolve(store[k] ?? null)),
      set: vi.fn((k: string, v: unknown) => { store[k] = v; return Promise.resolve(null); }),
    },
    copy: vi.fn((_text: string) => Promise.resolve(null)),
    paste: vi.fn((_text: string) => Promise.resolve(null)),
    toast: vi.fn((_text: string) => Promise.resolve(null)),
    close: vi.fn(() => Promise.resolve(null)),
  };
  return { on, store, glz };
}

// monta o body do index.html (sem os <script>) e roda os scripts com o glz falso
export function boot(plugin: string, sel = ''): Fake {
  const html = readFileSync(resolve(root, plugin, 'panel', 'index.html'), 'utf8');
  const body = html.slice(html.indexOf('<body>') + 6, html.indexOf('</body>'));
  document.body.innerHTML = body.replace(/<script[^>]*><\/script>/g, '');
  const f = fakeGlz(sel);
  const code = scripts(plugin).map((s) => readFileSync(find(plugin, s), 'utf8')).join('\n;\n');
  new Function('glz', code)(f.glz);
  return f;
}

export const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

// muda o valor de um campo e avisa o painel como o navegador faria
export function type(id: string, value: string) {
  const e = $<HTMLInputElement>(id);
  e.value = value;
  e.dispatchEvent(new Event('input', { bubbles: true }));
  e.dispatchEvent(new Event('change', { bubbles: true }));
}
