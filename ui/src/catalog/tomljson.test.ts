// @vitest-environment happy-dom
// plugin toml-json: TOML ↔ JSON
import { describe, expect, it } from 'vitest';
import { $, boot, lib } from './load';

type R = { out: string; dir: string } | { error: string };
const T = lib<{ convert(t: string, dir: string, indent: number): R }>('toml-json', 'tomljson.js', 'GlzTomlJson', ['jsonerr.js', 'smol-toml.js']);
const err = (r: R) => (r as { error: string }).error;

describe('toml-json', () => {
  it('TOML vira JSON: datas em texto ISO, inteiro grande exato', () => {
    expect(T.convert('[srv]\nport = 8080\nat = 1979-05-27T07:32:00Z\nbig = 9007199254740993', 'auto', 2)).toEqual({
      out: '{\n  "srv": {\n    "port": 8080,\n    "at": "1979-05-27T07:32:00.000Z",\n    "big": 9007199254740993\n  }\n}\n', dir: 't2j' });
  });

  it('JSON vira TOML', () => {
    expect(T.convert('{"s":"x","a":{"b":[1,2]}}', 'auto', 2)).toEqual({ out: 's = "x"\n\n[a]\nb = [ 1, 2 ]\n', dir: 'j2t' });
  });

  it('erros: chave repetida com linha, null, raiz que não é objeto', () => {
    expect(err(T.convert('a = 1\na = 2', 't2j', 2))).toMatch(/^TOML, linha 2: /);
    expect(err(T.convert('{"a":{"b":null}}', 'j2t', 2))).toBe('TOML não tem null (em a.b)');
    expect(err(T.convert('[1]', 'j2t', 2))).toBe('TOML precisa de um objeto na raiz');
  });

  it('painel: abre com a seleção e mostra o sentido', async () => {
    const { on } = boot('toml-json', 'a = 1');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('{\n  "a": 1\n}\n');
    expect($('note').textContent).toBe('TOML → JSON');
  });
});
