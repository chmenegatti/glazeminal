// @vitest-environment happy-dom
// plugins color e base-conv
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type Row = { label: string; value: string };
type Rgba = { r: number; g: number; b: number; a: number };
const Co = lib<{ parse(s: string): Rgba | null; formats(c: Rgba): Row[] }>('color', 'color.js', 'GlzColor');
const Ba = lib<{ parse(s: string, base: string): { n: bigint; base: number } | { error: string }; rows(n: bigint): Row[] }>('base-conv', 'base.js', 'GlzBase');

const fm = (s: string) => Object.fromEntries(Co.formats(Co.parse(s) as Rgba).map((r) => [r.label, r.value]));

describe('color', () => {
  it('lê hex, rgb, hsl e nomes', () => {
    expect(Co.parse('#f80')).toEqual({ r: 255, g: 136, b: 0, a: 1 });
    expect(Co.parse('FF8800')).toEqual({ r: 255, g: 136, b: 0, a: 1 });
    expect(Co.parse('#ff880080')).toEqual({ r: 255, g: 136, b: 0, a: 128 / 255 });
    expect(Co.parse('rgb(255, 136, 0)')).toEqual({ r: 255, g: 136, b: 0, a: 1 });
    expect(Co.parse('rgba(255,136,0,.5)')).toEqual({ r: 255, g: 136, b: 0, a: 0.5 });
    expect(Co.parse('rgb(100% 0% 0% / 50%)')).toEqual({ r: 255, g: 0, b: 0, a: 0.5 });
    expect(Co.parse('hsl(120, 100%, 25%)')).toEqual({ r: 0, g: 128, b: 0, a: 1 });
    expect(Co.parse('hsl(240deg 100% 50% / 0.25)')).toEqual({ r: 0, g: 0, b: 255, a: 0.25 });
    expect(Co.parse('Tomato')).toEqual({ r: 255, g: 99, b: 71, a: 1 });
    expect(Co.parse('rgb(300, 0, 0)')).toBe(null);
    expect(Co.parse('#ggg')).toBe(null);
    expect(Co.parse('azulado')).toBe(null);
  });

  it('escreve os formatos (com alfa só quando < 1) e o nome exato', () => {
    expect(fm('#ff6347')).toEqual({ HEX: '#ff6347', RGB: 'rgb(255, 99, 71)', HSL: 'hsl(9, 100%, 64%)', Nome: 'tomato' });
    expect(fm('rgba(0,0,0,0.5)')).toEqual({ HEX: '#00000080', RGB: 'rgba(0, 0, 0, 0.5)', HSL: 'hsla(0, 0%, 0%, 0.5)' });
  });

  it('painel: amostra com a cor e cola o hex', async () => {
    const { on, glz } = boot('color', 'color: #f80;');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('rgb(255, 136, 0)');
    expect($('swatch').style.background).not.toBe('');
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('#ff8800');
    type('input', 'nada');
    await expect.poll(() => $('err').textContent).toBe('não reconheço a cor: use #hex, rgb(), hsl() ou um nome');
  });
});

describe('base-conv', () => {
  it('lê com prefixo, _ e sinal; base escolhida', () => {
    expect(Ba.parse('0xff', 'auto')).toEqual({ n: 255n, base: 16 });
    expect(Ba.parse('0b1010_1010', 'auto')).toEqual({ n: 170n, base: 2 });
    expect(Ba.parse('0o17', 'auto')).toEqual({ n: 15n, base: 8 });
    expect(Ba.parse('-42', 'auto')).toEqual({ n: -42n, base: 10 });
    expect(Ba.parse('1_000_000', 'auto')).toEqual({ n: 1000000n, base: 10 });
    expect(Ba.parse('deadbeef', 'auto')).toEqual({ n: 3735928559n, base: 16 });
    expect(Ba.parse('101', '2')).toEqual({ n: 5n, base: 2 });
    expect(Ba.parse('777', '8')).toEqual({ n: 511n, base: 8 });
    expect(Ba.parse('12', '2')).toEqual({ error: 'dígito "2" não existe na base 2' });
    expect(Ba.parse('0x', 'auto')).toEqual({ error: 'número vazio' });
    expect(Ba.parse('1.5', 'auto')).toEqual({ error: 'só inteiros' });
  });

  it('as quatro bases, inteiros grandes exatos', () => {
    const m = (n: bigint) => Object.fromEntries(Ba.rows(n).map((r) => [r.label, r.value]));
    expect(m(255n)).toEqual({ Decimal: '255', Hexadecimal: '0xff', Octal: '0o377', Binário: '0b11111111', Bits: '8' });
    expect(m(-10n)).toEqual({ Decimal: '-10', Hexadecimal: '-0xa', Octal: '-0o12', Binário: '-0b1010', Bits: '4' });
    expect(m(2n ** 70n).Decimal).toBe('1180591620717411303424');
    expect(m(0n).Bits).toBe('0');
  });

  it('painel: abre com a seleção e cola o decimal', async () => {
    const { on, glz } = boot('base-conv', '0x1F');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('0b11111');
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('31');
  });
});
