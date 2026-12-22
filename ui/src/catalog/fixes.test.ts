// @vitest-environment happy-dom
// correções da revisão final da parte 2
import { describe, expect, it, vi } from 'vitest';
import { lib } from './load';

const JE = lib<{ message(text: string, e: Error): string; locate(text: string): number }>('_lib', 'jsonerr.js', 'GlzJsonErr');
type R = { out: string } | { error: string };
const Go = lib<{ generate(j: string, root: string, inline: boolean): R }>('json-go', 'jsongo.js', 'GlzJsonGo', ['jsonerr.js', 'jsonshape.js']);
const Y = lib<{ convert(t: string, d: string, i: number): R }>('yaml-json', 'yamljson.js', 'GlzYamlJson', ['jsonerr.js', 'js-yaml.js']);
const Rows = lib<{ show(t: HTMLElement, rows: { label: string; value: string }[]): void }>('_lib', 'rows.js', 'GlzRows');
const J = lib<{ decode(t: string, now?: number): { times: unknown[] } | { error: string } }>('jwt', 'jwt.js', 'GlzJwt', ['bytes.js', 'hash.js', 'time.js']);

describe('erro de JSON com linha e coluna, qualquer que seja o motor', () => {
  it('acha o ponto do erro', () => {
    expect(JE.locate('{"a":}')).toBe(5);
    expect(JE.locate('{\n  "a": x\n}')).toBe(9);
    expect(JE.locate('{"a":')).toBe(5);
    expect(JE.locate('[1,2] 3')).toBe(6);
    expect(JE.locate('{"a":"\\q"}')).toBe(7);
    expect(JE.locate('{"a":[1,{"b":true}]}')).toBe(-1);
  });

  it('mensagem com linha e coluna, sem repetir "JSON"; vale para a mensagem do WebKit', () => {
    expect(JE.message('{\n  "a": x\n}', new SyntaxError('JSON Parse error: Unexpected identifier "x"')))
      .toBe('JSON, linha 2, coluna 8: Unexpected identifier "x"');
    expect(JE.message('{"a":}', new SyntaxError('Unexpected token \'}\', "{"a":}" is not valid JSON')))
      .toBe('JSON, linha 1, coluna 6: Unexpected token \'}\'');
    expect(JE.message('{"a":', new SyntaxError('Unexpected end of JSON input'))).toBe('JSON, linha 1, coluna 6: Unexpected end of JSON input');
  });

  it('json-go e yaml-json usam', () => {
    expect((Go.generate('{\n"a":}', 'Root', false) as { error: string }).error).toMatch(/^JSON, linha 2, coluna 5: /);
    expect((Y.convert('{\n"a":}', 'j2y', 2) as { error: string }).error).toMatch(/^JSON, linha 2, coluna 5: /);
  });
});

describe('json-go com chaves que não cabem numa tag', () => {
  it('crase, vírgula e vazio viram comentário; "-" vira "-,"', () => {
    expect(Go.generate('{"x`y":1,"-":2,"a,b":3,"ok":4}', 'Root', false)).toEqual({ out: [
      'type Root struct {',
      '\tField1 int64 // chave "x`y" não cabe numa tag json',
      '\tField2 int64 `json:"-,"`',
      '\tField3 int64 // chave "a,b" não cabe numa tag json',
      '\tOk     int64 `json:"ok"`',
      '}', ''].join('\n') });
  });
});

describe('tabela de valores atualiza no lugar', () => {
  it('mesmos rótulos: as linhas ficam e o copiar manda o valor novo', () => {
    const copy = vi.fn();
    (globalThis as unknown as { glz: unknown }).glz = { copy };
    const t = document.createElement('table');
    const kit = new Function(require('node:fs').readFileSync(require('node:path').resolve(__dirname, '../../../plugins/_kit/kit.js'), 'utf8') + '\nreturn GlzKit;')();
    (globalThis as unknown as { GlzKit: unknown }).GlzKit = kit;
    Rows.show(t, [{ label: 'a', value: '1' }, { label: 'b', value: '2' }]);
    const btn = t.querySelector('button') as HTMLButtonElement;
    Rows.show(t, [{ label: 'a', value: '10' }, { label: 'b', value: '20' }]);
    expect(t.contains(btn)).toBe(true);
    expect(t.textContent).toContain('10');
    btn.click();
    expect(copy).toHaveBeenLastCalledWith('10');
    Rows.show(t, [{ label: 'c', value: '3' }]);
    expect(t.querySelectorAll('tr')).toHaveLength(1);
  });
});

describe('exceção não deixa resultado velho', () => {
  it('jwt com exp fora do alcance de Date não estoura', () => {
    const b = (o: object) => Buffer.from(JSON.stringify(o)).toString('base64url');
    const d = J.decode(b({ alg: 'HS256' }) + '.' + b({ exp: 1e20, iat: 1 }) + '.eA');
    expect('error' in d).toBe(false);
    expect((d as { times: { name: string }[] }).times.map((x) => x.name)).toEqual(['iat']);
  });
});
