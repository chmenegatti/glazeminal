// @vitest-environment happy-dom
// plugin xml-fmt: formata e confere XML
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type R = { out: string } | { error: string };
const X = lib<{ format(t: string, indent: number): R; minify(t: string): R }>('xml-fmt', 'xmlfmt.js', 'GlzXml');

describe('xml-fmt: xmlfmt.js', () => {
  it('formata: declaração, atributos, texto curto na linha, vazia, comentário', () => {
    expect(X.format('<?xml version="1.0"?><a x="1"><b>t</b><c/><!-- k --></a>', 2))
      .toEqual({ out: '<?xml version="1.0"?>\n<a x="1">\n  <b>t</b>\n  <c/>\n  <!-- k -->\n</a>' });
    expect(X.format('<a><b></b></a>', 4)).toEqual({ out: '<a>\n    <b></b>\n</a>' });
  });

  it('CDATA, DOCTYPE e atributo com > ficam intactos', () => {
    expect(X.format('<!DOCTYPE a [<!ENTITY e "x">]><a t="1>0"><![CDATA[ <x> ]]></a>', 2))
      .toEqual({ out: '<!DOCTYPE a [<!ENTITY e "x">]>\n<a t="1>0">\n  <![CDATA[ <x> ]]>\n</a>' });
  });

  it('texto misturado fica em linhas próprias', () => {
    expect(X.format('<p>oi <b>x</b> fim</p>', 2)).toEqual({ out: '<p>\n  oi\n  <b>x</b>\n  fim\n</p>' });
  });

  it('erros com linha', () => {
    expect(X.format('<a>\n<b></a>', 2)).toEqual({ error: 'linha 2: esperava </b>, veio </a>' });
    expect(X.format('<a>', 2)).toEqual({ error: 'linha 1: <a> não fechada' });
    expect(X.format('<a>\n</b>', 2)).toEqual({ error: 'linha 2: esperava </a>, veio </b>' });
    expect(X.format('</b>', 2)).toEqual({ error: 'linha 1: </b> sem abertura' });
    expect(X.format('<a\n<b>', 2)).toEqual({ error: 'linha 1: tag malformada' });
  });

  it('minify tira espaço entre tags e mantém o texto', () => {
    expect(X.minify('<a>\n  <b> t </b>\n  <c/>\n</a>')).toEqual({ out: '<a><b> t </b><c/></a>' });
  });

  it('1 MiB em menos de 1 s', () => {
    const big = '<r>' + '<item id="1"><n>nome</n><v>valor</v></item>'.repeat(25000) + '</r>';
    const t0 = performance.now();
    expect('out' in X.format(big, 2)).toBe(true);
    expect(performance.now() - t0).toBeLessThan(1000);
  });
});

describe('xml-fmt: painel', () => {
  it('formata a seleção, nota de válido; erro limpa a saída', async () => {
    const { on } = boot('xml-fmt', '<a><b>t</b></a>');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('<a>\n  <b>t</b>\n</a>');
    expect($('note').textContent).toBe('XML válido');
    $<HTMLInputElement>('minify').click();
    expect($('out').textContent).toBe('<a><b>t</b></a>');
    type('input', '<a>');
    await expect.poll(() => $('err').textContent).toBe('linha 1: <a> não fechada');
    expect($('out').textContent).toBe('');
  });
});
