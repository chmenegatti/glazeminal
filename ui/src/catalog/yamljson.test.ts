// @vitest-environment happy-dom
// plugin yaml-json: YAML ↔ JSON
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type R = { out: string; dir: string } | { error: string };
const Y = lib<{ convert(t: string, dir: string, indent: number): R }>('yaml-json', 'yamljson.js', 'GlzYamlJson', ['jsonerr.js', 'js-yaml.js']);

describe('yaml-json', () => {
  it('automático: YAML vira JSON e JSON vira YAML', () => {
    expect(Y.convert('a: 1\nb: [x, y]', 'auto', 2)).toEqual({ out: '{\n  "a": 1,\n  "b": [\n    "x",\n    "y"\n  ]\n}\n', dir: 'y2j' });
    expect(Y.convert('{"a":{"b":null}}', 'auto', 2)).toEqual({ out: 'a:\n  b: null\n', dir: 'j2y' });
    expect(Y.convert('{"a":{"b":1}}', 'j2y', 4)).toEqual({ out: 'a:\n    b: 1\n', dir: 'j2y' });
  });

  it('vários documentos viram lista; acentos e emoji passam', () => {
    expect(Y.convert('---\na: 1\n---\na: 2', 'auto', 2)).toEqual({ out: '[\n  {\n    "a": 1\n  },\n  {\n    "a": 2\n  }\n]\n', dir: 'y2j' });
    const j = Y.convert('é😀: "ç"', 'y2j', 2) as { out: string };
    expect(JSON.parse(j.out)).toEqual({ 'é😀': 'ç' });
    expect(Y.convert(j.out, 'j2y', 2)).toEqual({ out: 'é😀: ç\n', dir: 'j2y' });
  });

  it('erro com linha', () => {
    expect((Y.convert('a:\n\tb: 1', 'y2j', 2) as { error: string }).error).toMatch(/^YAML, linha 2: /);
    expect((Y.convert('{"a":', 'j2y', 2) as { error: string }).error).toMatch(/^JSON, linha 1, coluna 6: /);
  });

  it('painel: abre com a seleção, mostra o sentido; erro limpa a saída', async () => {
    const { on } = boot('yaml-json', 'a: 1');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('{\n  "a": 1\n}\n');
    expect($('note').textContent).toBe('YAML → JSON');
    type('dir', 'j2y');
    expect($('out').textContent).toBe('');
    expect($('err').textContent).toMatch(/^JSON, linha 1, coluna 1: /);
  });
});
