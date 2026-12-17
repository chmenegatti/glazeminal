// Nomes de imagem e de vídeo no texto da tela (saída do ls, find, tree…):
// ficam sublinhados e abrem com um clique. Extensões iguais às de
// internal/media; o Go confere se o arquivo existe na hora de abrir.

const NAME = String.raw`[\p{L}\p{N}_\-+@%]`;
const NAME_DOT = String.raw`[\p{L}\p{N}_.\-+@%]`;
const EXT = 'png|jpe?g|gif|webp|svg|bmp|ico|avif|mp4|webm|mkv|mov|m4v|ogv';
// caminho opcional + nome inteiro com a extensão. Os caminhos seguem os do
// hints do Go (o clique abre o que ele acha): /x/, ~/x/, ./x/, ../x/, ou
// pasta relativa cujo primeiro nome não tem + @ % (a/b/). Nem pedaço do fim
// de outro nome nem começo de um maior (x.png.bak, .oculto.png); colado
// depois de não ASCII ou da metade de um largo também não.
const DIR = String.raw`[\p{L}\p{N}_.\-~+@%]`;
const PATH = String.raw`(?:(?:~|\.{1,2})?/(?:${DIR}+/)*|[\p{L}\p{N}_.\-]+/(?:${NAME_DOT}+/)*)`;
const MEDIA_RE = new RegExp(
  String.raw`(?<![\p{L}\p{N}_.\-+@%/~\u0000\u{80}-\u{10FFFF}])${PATH}?${NAME}${NAME_DOT}*\.(?:${EXT})(?![\p{L}\p{N}_.\-+@%/])`,
  'giu',
);

export interface Span { start: number; end: number }

/** Colunas [start, end) de cada nome de mídia da linha; colunas contam
 * caracteres, como o rowText do renderer. */
export function mediaSpans(row: string): Span[] {
  const out: Span[] = [];
  for (const m of row.matchAll(MEDIA_RE)) {
    const start = Array.from(row.slice(0, m.index)).length;
    out.push({ start, end: start + Array.from(m[0]).length });
  }
  return out;
}

/** O nome de mídia sob a coluna col, ou null. */
export function mediaSpanAt(row: string, col: number): Span | null {
  return mediaSpans(row).find((s) => col >= s.start && col < s.end) ?? null;
}
