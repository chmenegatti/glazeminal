// @vitest-environment happy-dom
// lógica do painel do plugin snippets (plugins/snippets/panel/list.js)
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it, vi } from 'vitest';

type Snip = { name: string; cmd: string; tags: string[] };
type List = {
  match(s: Snip, q: string): boolean;
  sortSnippets(list: (Snip & { id: string })[]): (Snip & { id: string })[];
  newID(): string;
  parseTags(s: string): string[];
  fromStore(keys: string[], get: (k: string) => unknown): (Snip & { id: string })[];
};
const L = new Function(readFileSync(resolve(__dirname, '../../plugins/snippets/panel/list.js'), 'utf8') + '\nreturn GlzSnippets;')() as List;

const kub = { name: 'Pods de produção', cmd: 'kubectl get pods -n prod', tags: ['k8s', 'prod'] };

describe('snippets: list.js', () => {
  it('busca por palavras em nome, comando e tags, sem acento e sem caixa', () => {
    expect(L.match(kub, '')).toBe(true);
    expect(L.match(kub, 'kub prod')).toBe(true);
    expect(L.match(kub, 'PRODUCAO')).toBe(true);
    expect(L.match(kub, 'k8s pods')).toBe(true);
    expect(L.match(kub, 'kub docker')).toBe(false);
  });

  it('ordena por nome', () => {
    const l = [{ id: '1', name: 'b', cmd: '', tags: [] }, { id: '2', name: 'Á', cmd: '', tags: [] }, { id: '3', name: 'c', cmd: '', tags: [] }];
    expect(L.sortSnippets(l).map((s) => s.id)).toEqual(['2', '1', '3']);
  });

  it('ids únicos', () => {
    const ids = new Set(Array.from({ length: 200 }, () => L.newID()));
    expect(ids.size).toBe(200);
  });

  it('tags separadas por vírgula ou espaço, sem repetir', () => {
    expect(L.parseTags(' k8s, prod  prod,,dev ')).toEqual(['k8s', 'prod', 'dev']);
  });

  it('lê do storage só as chaves s:<id> válidas', () => {
    const data: Record<string, unknown> = { 's:a': kub, 's:b': { name: 'x' }, 'outra': kub, 's:c': null };
    const l = L.fromStore(Object.keys(data), (k) => data[k]);
    expect(l.map((s) => s.id)).toEqual(['a']);
    expect(l[0].name).toBe(kub.name);
  });
});

describe('snippets: panel.js', () => {
  const dir = resolve(__dirname, '../../plugins/snippets/panel');
  function boot() {
    const html = readFileSync(resolve(dir, 'index.html'), 'utf8');
    document.body.innerHTML = html.slice(html.indexOf('<body>') + 6, html.indexOf('<script src="panel.js">'));
    const on: Record<string, (d: unknown) => void> = {};
    const set = vi.fn(() => Promise.resolve(null));
    const glz = {
      storage: { keys: () => Promise.resolve([]), get: () => Promise.resolve(null), set },
      paste: vi.fn(() => Promise.resolve(null)), toast: vi.fn(() => Promise.resolve(null)),
      on: (ev: string, fn: (d: unknown) => void) => { on[ev] = fn; },
    };
    new Function('glz', 'GlzSnippets', readFileSync(resolve(dir, 'panel.js'), 'utf8'))(glz, L);
    return { on, set };
  }

  // o iframe é sandbox sem allow-forms: submit de <form> não dispara
  it('salvar não depende de <form> (clique e Enter gravam)', async () => {
    const { on, set } = boot();
    on.open({ mode: 'new', cmd: 'ls -la' });
    expect(document.querySelector('form')).toBeNull();
    const inputs = document.querySelectorAll('#main input');
    (inputs[0] as HTMLInputElement).value = 'Lista';
    const save = [...document.querySelectorAll('#main button')].find((b) => b.textContent === 'Salvar') as HTMLButtonElement;
    save.click();
    expect(set).toHaveBeenCalledWith(expect.stringMatching(/^s:/), { name: 'Lista', cmd: 'ls -la', tags: [] });
    on.open({ mode: 'new', cmd: 'pwd' });
    const name = document.querySelector('#main input') as HTMLInputElement;
    name.value = 'Onde';
    name.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    expect(set).toHaveBeenLastCalledWith(expect.stringMatching(/^s:/), { name: 'Onde', cmd: 'pwd', tags: [] });
  });

  // colar várias linhas só vale em terminal com bracketed paste (bash, zsh, fish)
  it('avisa quando o comando tem várias linhas', () => {
    const { on } = boot();
    const note = () => (document.querySelector('#main .note') as HTMLElement | null);
    on.open({ mode: 'new', cmd: 'ls -la\n' }); // quebra no fim não conta
    expect(note()?.hidden).toBe(true);
    const cmd = document.querySelector('#main textarea') as HTMLTextAreaElement;
    cmd.value = 'cd /tmp\nls';
    cmd.dispatchEvent(new Event('input', { bubbles: true }));
    expect(note()?.hidden).toBe(false);
    expect(note()?.textContent).toMatch(/várias linhas/i);
    on.open({ mode: 'new', cmd: 'a\nb' });
    expect(note()?.hidden).toBe(false);
  });
});
