// @vitest-environment happy-dom
// plugin csv-table: CSV/TSV em tabela
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type Rows = string[][];
type C = {
  parse(t: string, d?: string): { rows: Rows; delim: string } | { error: string };
  sort(rows: Rows, col: number, desc: boolean, header?: boolean): Rows;
  toJSON(rows: Rows, header: boolean): string;
  toMarkdown(rows: Rows, header: boolean): string;
};
const C = lib<C>('csv-table', 'csv.js', 'GlzCsv');

describe('csv-table: csv.js', () => {
  it('RFC 4180: aspas, aspas dobradas, quebra dentro de aspas, CRLF', () => {
    expect(C.parse('a,b\n1,"x, ""y"""\n')).toEqual({ rows: [['a', 'b'], ['1', 'x, "y"']], delim: ',' });
    expect(C.parse('a;b\r\n"1\n2";3')).toEqual({ rows: [['a', 'b'], ['1\n2', '3']], delim: ';' });
    expect(C.parse('a,b\n,\n')).toEqual({ rows: [['a', 'b'], ['', '']], delim: ',' });
  });

  it('escolhe o separador', () => {
    expect((C.parse('a\tb\n1\t2') as { delim: string }).delim).toBe('\t');
    expect((C.parse('a|b|c\n1|2|3') as { delim: string }).delim).toBe('|');
    expect((C.parse('a, b;c\n1, 2;3') as { delim: string }).delim).toBe(',');
    expect((C.parse('a;b\n1;2', ',') as { rows: Rows }).rows).toEqual([['a;b'], ['1;2']]);
  });

  it('aspas abertas dão erro com a linha', () => {
    expect(C.parse('a,b\n"x,1')).toEqual({ error: 'aspas abertas na linha 2' });
  });

  it('ordena: cabeçalho fica, número como número, texto em pt-BR', () => {
    const r = [['n', 't'], ['10', 'é'], ['9', 'e'], ['x', 'f']];
    expect(C.sort(r, 0, false).map((x) => x[0])).toEqual(['n', '9', '10', 'x']);
    expect(C.sort(r, 0, true).map((x) => x[0])).toEqual(['n', 'x', '10', '9']);
    expect(C.sort(r, 1, false).map((x) => x[1])).toEqual(['t', 'e', 'é', 'f']);
    expect(C.sort([['b'], ['a']], 0, false, false)).toEqual([['a'], ['b']]);
  });

  it('JSON e Markdown', () => {
    expect(C.toMarkdown([['a|b', 'c'], ['1', '2']], true)).toBe('| a\\|b | c |\n| --- | --- |\n| 1 | 2 |');
    expect(C.toMarkdown([['1', '2'], ['3']], false)).toBe('| col1 | col2 |\n| --- | --- |\n| 1 | 2 |\n| 3 |  |');
    expect(JSON.parse(C.toJSON([['a', 'b'], ['1', '2'], ['3']], true))).toEqual([{ a: '1', b: '2' }, { a: '3', b: '' }]);
    expect(JSON.parse(C.toJSON([['1', '2']], false))).toEqual([['1', '2']]);
  });

  it('200 mil linhas em menos de 1 s', () => {
    const big = 'a,b,c\n' + '1,"dois, 2",três\n'.repeat(200000);
    const t0 = performance.now();
    const r = C.parse(big) as { rows: Rows };
    expect(performance.now() - t0).toBeLessThan(1000);
    expect(r.rows).toHaveLength(200001);
  });
});

describe('csv-table: painel', () => {
  it('mostra no máximo 1000 linhas, com aviso; clique no cabeçalho ordena', async () => {
    const { on, glz } = boot('csv-table', 'n,t\n' + Array.from({ length: 1500 }, (_, i) => `${1500 - i},x`).join('\n'));
    on.open(null);
    await expect.poll(() => $('table').querySelectorAll('tbody tr').length).toBe(1000);
    expect($('note').textContent).toBe('1500 linhas × 2 colunas · mostrando 1000');
    ($('table').querySelector('th') as HTMLElement).click();
    expect($('table').querySelector('tbody td')?.textContent).toBe('1');
    $('md').click();
    expect(String(glz.copy.mock.calls.at(-1)?.[0])).toMatch(/^\| n \| t \|\n\| --- \| --- \|\n\| 1 \| x \|/);
  });

  it('erro limpa a tabela; sem cabeçalho numera as colunas', async () => {
    const { on } = boot('csv-table', 'a,b\n1,2');
    on.open(null);
    await expect.poll(() => $('table').querySelectorAll('th').length).toBe(2);
    $<HTMLInputElement>('header').click();
    expect($('table').querySelector('th')?.textContent).toBe('col1');
    type('input', '"a');
    await expect.poll(() => $('err').textContent).toBe('aspas abertas na linha 1');
    expect($('table').innerHTML).toBe('');
  });
});
