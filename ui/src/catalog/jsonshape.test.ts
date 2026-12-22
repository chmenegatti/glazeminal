// @vitest-environment happy-dom
// plugins json-go e json-ts: forma do JSON (_lib/jsonshape.js) e geração de tipos
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type Field = { key: string; shape: Shape; optional: boolean; nullable: boolean };
type Shape = { kind: string; of?: Shape; fields?: Field[] };
const S = lib<{ infer(v: unknown): Shape; words(k: string): string[] }>('_lib', 'jsonshape.js', 'GlzShape');
type R = { out: string } | { error: string };
const Go = lib<{ generate(j: string, root: string, inline: boolean): R }>('json-go', 'jsongo.js', 'GlzJsonGo', ['jsonerr.js', 'jsonshape.js']);
const Ts = lib<{ generate(j: string, root: string, useType: boolean): R }>('json-ts', 'jsonts.js', 'GlzJsonTs', ['jsonerr.js', 'jsonshape.js']);

const sample = '{"user_id":1,"tags":["x"],"addr":{"zip":"1"},"items":[{"n":1},{}],"score":1.5,"ok":null,"url":"u"}';

describe('_lib/jsonshape.js', () => {
  it('lista de objetos junta as chaves: ausente vira opcional, null vira nullable, int+float é float', () => {
    const s = S.infer([{ a: 1 }, { a: 1.5, b: null }]);
    expect(s.kind).toBe('array');
    const f = s.of?.fields ?? [];
    expect(f.map((x) => [x.key, x.shape.kind, x.optional, x.nullable])).toEqual([['a', 'float', false, false], ['b', 'null', true, true]]);
    expect(S.infer([]).of?.kind).toBe('null');
    expect(S.infer([1, 'a']).of?.kind).toBe('any');
    expect(S.infer([{ a: 1 }, { a: null }]).of?.fields?.[0]).toMatchObject({ shape: { kind: 'int' }, nullable: true, optional: false });
  });

  it('palavras da chave', () => {
    expect(S.words('userID')).toEqual(['user', 'ID']);
    expect(S.words('user_id')).toEqual(['user', 'id']);
    expect(S.words('user-id')).toEqual(['user', 'id']);
    expect(S.words('HTTPServer')).toEqual(['HTTP', 'Server']);
  });
});

describe('json-go', () => {
  it('struct com siglas, tags, tipos aninhados e omitempty (formato do gofmt)', () => {
    expect(Go.generate(sample, 'Root', false)).toEqual({ out: [
      'type Root struct {',
      '\tUserID int64    `json:"user_id"`',
      '\tTags   []string `json:"tags"`',
      '\tAddr   Addr     `json:"addr"`',
      '\tItems  []Item   `json:"items"`',
      '\tScore  float64  `json:"score"`',
      '\tOk     any      `json:"ok"`',
      '\tURL    string   `json:"url"`',
      '}',
      '',
      'type Addr struct {',
      '\tZip string `json:"zip"`',
      '}',
      '',
      'type Item struct {',
      '\tN int64 `json:"n,omitempty"`',
      '}',
      '',
    ].join('\n') });
  });

  it('chave que não vira nome, nullable escalar, raiz lista, vazio, struct anônima', () => {
    expect(Go.generate('{"1a":1,"a b":"x","v":[1,null]}', 'T', false)).toEqual({ out:
      'type T struct {\n\tField1 int64   `json:"1a"`\n\tField2 string  `json:"a b"`\n\tV      []int64 `json:"v"`\n}\n' });
    expect(Go.generate('[{"a":1},{"a":null}]', 'Root', false)).toEqual({ out:
      'type Root []Item\n\ntype Item struct {\n\tA *int64 `json:"a"`\n}\n' });
    expect(Go.generate('{}', 'Root', false)).toEqual({ out: 'type Root struct{}\n' });
    expect(Go.generate('{"a":{"b":1}}', 'Root', true)).toEqual({ out:
      'type Root struct {\n\tA struct {\n\t\tB int64 `json:"b"`\n\t} `json:"a"`\n}\n' });
    // gofmt: o nome do campo de várias linhas alinha com o bloco de cima, e o bloco termina nele
    expect(Go.generate('{"n":1,"meta":{"a":1},"zz":"x"}', 'Root', true)).toEqual({ out:
      'type Root struct {\n\tN    int64 `json:"n"`\n\tMeta struct {\n\t\tA int64 `json:"a"`\n\t} `json:"meta"`\n\tZz string `json:"zz"`\n}\n' });
    expect(Go.generate('{"x":{"a":1},"y":{"x":{"b":2}}}', 'Root', false)).toMatchObject({ out: expect.stringContaining('type X2 struct') });
  });

  it('JSON inválido', () => {
    expect((Go.generate('{"a":}', 'Root', false) as { error: string }).error).toMatch(/^JSON, linha 1, coluna 6: /);
  });
});

describe('json-ts', () => {
  it('interface com opcional, null e tipos aninhados', () => {
    expect(Ts.generate(sample, 'Root', false)).toEqual({ out: [
      'export interface Root {',
      '  user_id: number;',
      '  tags: string[];',
      '  addr: Addr;',
      '  items: Item[];',
      '  score: number;',
      '  ok: unknown | null;',
      '  url: string;',
      '}',
      '',
      'export interface Addr {',
      '  zip: string;',
      '}',
      '',
      'export interface Item {',
      '  n?: number;',
      '}',
      '',
    ].join('\n') });
  });

  it('type, chave entre aspas, raiz lista', () => {
    expect(Ts.generate('{"a-b":true,"c":[{"d":null}]}', 'T', true)).toEqual({ out:
      'export type T = {\n  "a-b": boolean;\n  c: C[];\n};\n\nexport type C = {\n  d: unknown | null;\n};\n' });
    expect(Ts.generate('[1,2]', 'Root', false)).toEqual({ out: 'export type Root = number[];\n' });
  });
});

describe('painéis', () => {
  it('json-go gera da seleção e troca o nome da raiz', async () => {
    const { on } = boot('json-go', '{"a":1}');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('type Root struct {\n\tA int64 `json:"a"`\n}\n');
    type('root', 'Coisa');
    await expect.poll(() => $('out').textContent).toMatch(/^type Coisa struct/);
    type('input', '{');
    await expect.poll(() => $('err').textContent).toMatch(/^JSON/);
    expect($('out').textContent).toBe('');
  });

  it('json-ts gera da seleção', async () => {
    const { on } = boot('json-ts', '{"a":1}');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('export interface Root {\n  a: number;\n}\n');
    $<HTMLInputElement>('type').click();
    expect($('out').textContent).toBe('export type Root = {\n  a: number;\n};\n');
  });
});
