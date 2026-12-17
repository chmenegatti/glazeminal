import { describe, expect, it } from 'vitest';
import { mediaSpanAt, mediaSpans } from './medialinks';

describe('mediaSpans', () => {
  it('nomes soltos de imagem e vídeo, nada de outros nem de pedaço', () => {
    expect(mediaSpans('foto.png  aula.MP4  leia.txt  x.png.bak')).toEqual([{ start: 0, end: 8 }, { start: 10, end: 18 }]);
  });
  it('acento inteiro; emoji no nome não vira pedaço', () => {
    expect(mediaSpans('férias.png')).toEqual([{ start: 0, end: 10 }]);
    expect(mediaSpans('foto😀.png')).toEqual([]);
    // colado depois de caractere não ASCII (ou da metade de um largo), como o hints do Go
    expect(mediaSpans('😀x.png')).toEqual([]);
    expect(mediaSpans('日\u0000a.png')).toEqual([]);
  });
  it('caminhos inteiros', () => {
    expect(mediaSpans('./a/b.jpg /x/y.webm ~/v/c.mkv')).toEqual([{ start: 0, end: 9 }, { start: 10, end: 19 }, { start: 20, end: 29 }]);
  });
  it('colunas contam caracteres (largo antes do nome)', () => {
    expect(mediaSpans('日 a.gif')).toEqual([{ start: 2, end: 7 }]);
  });
  it('linha do ls -la', () => {
    const row = '-rw-r--r-- 1 eu eu 1234 dez 17 10:00 clipe.webm';
    expect(mediaSpans(row)).toEqual([{ start: 37, end: 47 }]);
  });
});

describe('mediaSpans igual ao hints do Go (o clique abre o que está sublinhado)', () => {
  it('oculto solto não sublinha (o Go não acha)', () => {
    expect(mediaSpans('ls -a: .capa.png')).toEqual([]);
  });
  it('pasta com + @ % no começo não sublinha (o Go pegaria outro trecho)', () => {
    expect(mediaSpans(' a@b/f.png')).toEqual([]);
    expect(mediaSpans(' c++/foto.png')).toEqual([]);
  });
  it('~ só como ~/', () => {
    expect(mediaSpans(' ~x.png')).toEqual([]);
    expect(mediaSpans(' ~foo/x.png')).toEqual([]);
    expect(mediaSpans(' ~/x.png')).toEqual([{ start: 1, end: 8 }]);
  });
  it('depois da primeira barra, + @ % valem', () => {
    expect(mediaSpans('/a+b/c@d/f.png')).toEqual([{ start: 0, end: 14 }]);
  });
});

describe('mediaSpanAt', () => {
  it('trecho sob a coluna, ou null', () => {
    expect(mediaSpanAt('ver a.png', 6)).toEqual({ start: 4, end: 9 });
    expect(mediaSpanAt('ver a.png', 1)).toBeNull();
  });
});
