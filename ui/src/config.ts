// Config que o Go manda ({t:"config"}) e que o front aplica sozinho.
import { DEFAULT_FONT_FAMILY } from './font';
import type { FontSpec } from './renderer';

export interface UIConfig {
  font: { family: string; size: number; lineHeight: number; padding: number; ligatures?: boolean };
  cursor: { style: string; blink: boolean };
  keys: Record<string, string[]>;
  selection: number;
  background: number;
  /** cor do texto e de destaque do tema (painéis de plugin) */
  foreground?: number;
  accent?: number;
  /** as 16 cores ANSI do tema (painéis de plugin) */
  ansi?: number[];
  /** mpv no PATH: vídeos da saída que não tocam oferecem Abrir no mpv */
  mpv?: boolean;
}

export function fontSpec(c: UIConfig): FontSpec {
  const fam = c.font.family.replace(/["\\]/g, '').trim();
  return {
    family: fam ? `"${fam}", ${DEFAULT_FONT_FAMILY}` : DEFAULT_FONT_FAMILY,
    sizePx: c.font.size > 0 ? c.font.size : 14,
    lineHeight: c.font.lineHeight > 0 ? c.font.lineHeight : 1.2,
    ligatures: c.font.ligatures === true,
  };
}
