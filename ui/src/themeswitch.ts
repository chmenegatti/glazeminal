// Modelo da lista de troca de tema (Ctrl+Shift+.): itens com amostra.
import { normalize } from './prefs';

export interface ThemeInfo { name: string; fg: number; bg: number; ansi: number[] }
export type ThemeItem = ThemeInfo & { label: string; active: boolean };

/** temas na ordem recebida, filtrados por q sem acento nem maiúsculas,
 * com o tema em vigor marcado */
export function themeItems(themes: ThemeInfo[], active: string, q: string): ThemeItem[] {
  const n = normalize(q.trim());
  return themes
    .filter((t) => !n || normalize(t.name).includes(n))
    .map((t) => ({ ...t, label: t.name, active: t.name === active }));
}

/** aviso no canto quando a troca rápida não gravou (diz o perfil, se era nele) */
export function themeNotice(w: { text: string; profile?: string }): string {
  return `Tema não trocado${w.profile ? ` (perfil ${w.profile})` : ''}: ${w.text}`;
}
