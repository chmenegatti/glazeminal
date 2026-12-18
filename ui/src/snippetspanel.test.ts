// lógica do painel do plugin snippets (plugins/snippets/panel/list.js)
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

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
