// @vitest-environment happy-dom
// plugins diff, case, count e lines
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type Op = { t: ' ' | '-' | '+'; s: string; eol: boolean };
const D = lib<{ lines(a: string, b: string, max?: number): Op[] | { error: string }; unified(ops: Op[], ctx?: number): string }>('diff', 'diff.js', 'GlzDiff');
type Row = { label: string; value: string };
const Ca = lib<{ words(s: string): string[]; all(s: string): Row[] }>('case', 'case.js', 'GlzCase');
const Co = lib<{ count(s: string): Row[] }>('count', 'count.js', 'GlzCount');
const L = lib<{ run(t: string, op: string, o?: { ci?: boolean; rand?: (n: number) => number }): { out: string; note: string } }>('lines', 'lines.js', 'GlzLines');

const ops = (a: string, b: string) => (D.lines(a, b) as Op[]).map((o) => o.t + o.s).join('|');

describe('diff', () => {
  it('diferença mínima por linha', () => {
    expect(ops('a\nb\nc\n', 'a\nx\nc\n')).toBe(' a|-b|+x| c');
    expect(ops('a\nb\n', 'a\nb\nc\n')).toBe(' a| b|+c');
    expect(ops('', 'a\n')).toBe('+a');
    expect(ops('x\ny\n', 'x\ny\n')).toBe(' x| y');
    expect(ops('a\nb\nc\nd\n', 'b\nc\nd\ne\n')).toBe('-a| b| c| d|+e');
  });

  it('linha final sem \\n é diferente e o unificado avisa', () => {
    expect(ops('a\nb', 'a\nb\n')).toBe(' a|-b|+b');
    const u = D.unified(D.lines('a\nb', 'a\nb\n') as Op[]);
    expect(u).toBe('--- a\n+++ b\n@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+b\n');
  });

  it('unificado com contexto de 3 e trechos separados', () => {
    const a = Array.from({ length: 20 }, (_, i) => 'l' + i).join('\n') + '\n';
    const b = a.replace('l2\n', 'L2\n').replace('l17\n', 'L17\n');
    const u = D.unified(D.lines(a, b) as Op[]);
    expect(u.split('\n').filter((l) => l.startsWith('@@'))).toEqual(['@@ -1,6 +1,6 @@', '@@ -15,6 +15,6 @@']);
  });

  it('diferença grande demais dá erro em vez de travar', () => {
    const a = Array.from({ length: 3000 }, (_, i) => 'a' + i).join('\n');
    const b = Array.from({ length: 3000 }, (_, i) => 'b' + i).join('\n');
    expect(D.lines(a, b, 1000)).toEqual({ error: 'diferença grande demais (mais de 1000 linhas mudaram)' });
  });

  it('painel: compara as duas caixas e destaca', async () => {
    const { on, glz } = boot('diff', 'um\ndois\n');
    on.open(null);
    type('input2', 'um\nDOIS\n');
    await expect.poll(() => document.querySelectorAll('#out .del').length).toBe(1);
    expect(document.querySelectorAll('#out .add')).toHaveLength(1);
    expect($('note').textContent).toBe('+1 −1');
    $('copy').click();
    expect(glz.copy).toHaveBeenCalledWith('--- a\n+++ b\n@@ -1,2 +1,2 @@\n um\n-dois\n+DOIS\n');
    type('input2', 'um\ndois\n');
    await expect.poll(() => $('note').textContent).toBe('iguais');
  });
});

describe('case', () => {
  it('quebra em palavras por separador e por troca de caixa', () => {
    expect(Ca.words('getHTTPResponse_code-v2 ok')).toEqual(['get', 'HTTP', 'Response', 'code', 'v2', 'ok']);
    expect(Ca.words('  olá   mundo ')).toEqual(['olá', 'mundo']);
    expect(Ca.words('MAX_SIZE')).toEqual(['MAX', 'SIZE']);
  });

  it('as seis formas', () => {
    expect(Object.fromEntries(Ca.all('user id da conta').map((r) => [r.label, r.value]))).toEqual({
      camelCase: 'userIdDaConta', PascalCase: 'UserIdDaConta', snake_case: 'user_id_da_conta',
      'kebab-case': 'user-id-da-conta', CONSTANTE: 'USER_ID_DA_CONTA', Título: 'User Id Da Conta',
    });
  });

  it('várias linhas: converte cada uma', () => {
    expect(Ca.all('a b\nc d').find((r) => r.label === 'snake_case')?.value).toBe('a_b\nc_d');
  });

  it('painel: tabela com as formas', async () => {
    const { on } = boot('case', 'minha variável');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('minhaVariável');
  });
});

describe('count', () => {
  const m = (s: string) => Object.fromEntries(Co.count(s).map((r) => [r.label, r.value]));
  it('caracteres por grafema, palavras, linhas e bytes', () => {
    expect(m('olá mundo\nsegunda-feira 👍🏽\n')).toEqual({
      Caracteres: '26', 'Pontos de código': '27', Palavras: '3', Linhas: '2', 'Bytes (UTF-8)': '34', 'Sem espaços': '22',
    });
    expect(m('')).toEqual({ Caracteres: '0', 'Pontos de código': '0', Palavras: '0', Linhas: '0', 'Bytes (UTF-8)': '0', 'Sem espaços': '0' });
    expect(m('e\u0301').Caracteres).toBe('1');
    expect(m('a\nb').Linhas).toBe('2');
  });

  it('painel: atualiza ao digitar', async () => {
    const { on } = boot('count', 'abc');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('Palavras');
    type('input', 'um dois três');
    await expect.poll(() => $<HTMLTableElement>('table').rows[2]?.cells[1].textContent).toBe('3');
  });
});

describe('lines', () => {
  it('ordenar (natural, pt-BR), inverter, tirar repetidas e vazias, aparar', () => {
    expect(L.run('item10\nitem2\nÁgua\nabacate\n', 'sort').out).toBe('abacate\nÁgua\nitem2\nitem10');
    expect(L.run('b\na\nc', 'sort-desc').out).toBe('c\nb\na');
    expect(L.run('a\nb\nc\n', 'reverse').out).toBe('c\nb\na');
    expect(L.run('a\nA\nb\na', 'unique')).toEqual({ out: 'a\nA\nb', note: '4 linhas → 3' });
    expect(L.run('a\nA\nb\na', 'unique', { ci: true }).out).toBe('a\nb');
    expect(L.run('a\n\n  \nb', 'blank').out).toBe('a\nb');
    expect(L.run('  a \n\tb', 'trim').out).toBe('a\nb');
  });

  it('embaralhar com sorteio injetado', () => {
    expect(L.run('1\n2\n3\n4', 'shuffle', { rand: () => 0 }).out).toBe('2\n3\n4\n1');
  });

  it('painel: troca de operação na hora; embaralha sem Math.random', async () => {
    const { on } = boot('lines', 'b\na\nb');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('a\nb\nb');
    const op = $<HTMLSelectElement>('op');
    op.value = 'unique';
    op.dispatchEvent(new Event('change', { bubbles: true }));
    expect($('out').textContent).toBe('b\na');
    op.value = 'shuffle';
    op.dispatchEvent(new Event('change', { bubbles: true }));
    expect($('out').textContent.split('\n').sort()).toEqual(['a', 'b', 'b']);
  });
});
