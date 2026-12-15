// Editor de atalhos (seção Atalhos das preferências): lógica pura. Grupos e
// rótulos vêm da ajuda (F1); as mudanças viram o mapa do keys-set
// ({ação: [teclas]} ou null = voltar ao padrão).
import { formatChord, HELP_SECTIONS } from './help';
import { normalize } from './prefs';

/** Um atalho como o Go manda (config.KeyState). */
export interface KeyState { action: string; keys: string[]; default: string[]; inFile: boolean; warning?: string }
export interface KeyRow extends KeyState { label: string }
export interface KeyGroup { title: string; rows: KeyRow[] }

/** Grupos na ordem da ajuda, só com as ações configuráveis do estado. */
export function keyGroups(state: KeyState[]): KeyGroup[] {
  const by = new Map(state.map((s) => [s.action, s]));
  const seen = new Set<string>();
  const out: KeyGroup[] = [];
  for (const [title, specs] of HELP_SECTIONS) {
    const rows: KeyRow[] = [];
    for (const [label, a] of specs) {
      const s = typeof a === 'string' ? by.get(a) : undefined;
      if (s) { rows.push({ ...s, label }); seen.add(s.action); }
    }
    if (rows.length) out.push({ title, rows });
  }
  const rest = state.filter((s) => !seen.has(s.action)).map((s) => ({ ...s, label: s.action }));
  if (rest.length) out.push({ title: 'Outras', rows: rest });
  return out;
}

/** Linhas que casam com a busca (rótulo, ação, tecla crua ou como aparece). */
export function filterKeyRows(groups: KeyGroup[], q: string): KeyGroup[] {
  const n = normalize(q.trim());
  if (!n) return groups;
  return groups
    .map((g) => ({
      title: g.title,
      rows: g.rows.filter((r) => normalize([r.label, r.action, ...r.keys, ...r.keys.map(formatChord)].join('\n')).includes(n)),
    }))
    .filter((g) => g.rows.length > 0);
}

/** Ação (outra que não action) que já usa chord, ou null. */
export function conflictOf(state: KeyState[], chord: string, action: string): string | null {
  return state.find((s) => s.action !== action && s.keys.includes(chord))?.action ?? null;
}

const SYMBOLS = new Set(['space', 'minus', 'equal', 'comma', 'period']);

/** A combinação é algo que os programas no terminal usam (deixariam de receber). */
export function reservedForTerminal(chord: string): boolean {
  const parts = chord.split('+');
  const key = parts.at(-1)!;
  const mods = parts.slice(0, -1).join('+');
  if (mods === '') return !/^f([1-9]|1[0-2])$/.test(key);
  if (mods === 'shift') return true;
  if (mods === 'ctrl') return key.length === 1 || SYMBOLS.has(key);
  return false;
}

type Change = Record<string, string[] | null>;

/** Põe chord em action; se outra ação o tinha, tira dela. */
export function addChord(state: KeyState[], action: string, chord: string): Record<string, string[]> {
  const cur = state.find((s) => s.action === action)?.keys ?? [];
  const out: Record<string, string[]> = { [action]: cur.includes(chord) ? [...cur] : [...cur, chord] };
  const owner = conflictOf(state, chord, action);
  if (owner) out[owner] = state.find((s) => s.action === owner)!.keys.filter((k) => k !== chord);
  return out;
}

export function removeChord(state: KeyState[], action: string, chord: string): Record<string, string[]> {
  return { [action]: (state.find((s) => s.action === action)?.keys ?? []).filter((k) => k !== chord) };
}

/** Volta ao padrão tudo o que está escrito no arquivo. */
export function restoreAll(state: KeyState[]): Change {
  return Object.fromEntries(state.filter((s) => s.inFile).map((s) => [s.action, null]));
}
