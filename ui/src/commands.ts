// Modelo da paleta de comandos (Ctrl+Shift+P): itens (ações, temas, perfis,
// seções das preferências), busca tolerante e recentes.
import { formatChord, HELP_SECTIONS } from './help';
import { normalize, SECTIONS } from './prefs';

export type CommandKind = 'action' | 'theme' | 'profile' | 'section' | 'plugin' | 'panel' | 'catalog';
export interface CommandItem { kind: CommandKind; id: string; label: string; chord: string; active: boolean }
export interface CommandSources {
  keys: Record<string, string[]>; themes: string[]; activeTheme: string;
  profiles: string[]; activeProfile: string; recents: string[];
  /** comandos dos plugins carregados */
  plugins?: PluginCommand[];
  /** painéis dos plugins carregados */
  panels?: { plugin: string; title: string }[];
  /** instalar, atualizar e desinstalar plugins do catálogo */
  catalog?: CatalogAction[];
}

/** ação do catálogo de plugins (mensagem plugins do Go) */
export interface CatalogAction { kind: 'install' | 'update' | 'remove'; name: string; description?: string; from?: string; to?: string }

/** mensagem ao Go do item do catálogo (id "kind/nome") */
export function catalogMsg(id: string): object {
  const i = id.indexOf('/');
  return { t: 'plugin-catalog', name: id.slice(i + 1), text: id.slice(0, i) };
}

function catalogLabel(a: CatalogAction): string {
  if (a.kind === 'install') return `Instalar plugin: ${a.name} — ${a.description ?? ''}`;
  if (a.kind === 'update') return `Atualizar plugin: ${a.name} (${a.from} → ${a.to})`;
  return `Desinstalar plugin: ${a.name}`;
}

/** comando oferecido por um plugin */
export interface PluginCommand { plugin: string; id: string; title: string }

/** mensagem ao Go do item de plugin (id "plugin/comando"; vazio = recarregar) */
export function pluginMsg(id: string): object {
  if (!id) return { t: 'plugins-reload' };
  const i = id.indexOf('/');
  return { t: 'plugin-cmd', name: id.slice(0, i), text: id.slice(i + 1) };
}

const MAX_RECENTS = 5;

/** ações sem atalho que o menu do botão direito tem */
const EXTRA: [id: string, label: string][] = [['select_all', 'Selecionar tudo'], ['open_config', 'Abrir configuração']];

/** 0 = começo de palavra, 1 = no meio, 2 = letras na ordem com buracos,
 * null = não casa. Sem acento e sem caixa. */
export function matchScore(q: string, label: string): number | null {
  const n = normalize(q.trim());
  if (!n) return 0;
  const l = normalize(label);
  let i = l.indexOf(n);
  let mid = false;
  while (i >= 0) {
    if (i === 0 || l[i - 1] === ' ' || l[i - 1] === ':') return 0;
    mid = true;
    i = l.indexOf(n, i + 1);
  }
  if (mid) return 1;
  let j = 0;
  for (const c of l) if (c === n[j]) j++;
  return j === n.length ? 2 : null;
}

function actions(keys: Record<string, string[]>): CommandItem[] {
  const out: CommandItem[] = [];
  const add = (id: string, label: string) =>
    out.push({ kind: 'action', id, label, chord: keys[id]?.[0] ? formatChord(keys[id][0]) : '', active: false });
  for (const [, specs] of HELP_SECTIONS) {
    for (const [label, a] of specs) if (typeof a === 'string' && a !== 'command_palette') add(a, label);
  }
  for (const [id, label] of EXTRA) add(id, label);
  return out;
}

/** itens para o filtro q, na ordem de exibição */
export function commandItems(src: CommandSources, q: string): CommandItem[] {
  const all = actions(src.keys);
  for (const t of src.themes) all.push({ kind: 'theme', id: t, label: `Tema: ${t}`, chord: '', active: t === src.activeTheme });
  if (src.profiles.length) {
    all.push({ kind: 'profile', id: '', label: 'Perfil: nenhum', chord: '', active: src.activeProfile === '' });
    for (const p of src.profiles) all.push({ kind: 'profile', id: p, label: `Perfil: ${p}`, chord: '', active: p === src.activeProfile });
  }
  for (const [id, label] of SECTIONS) all.push({ kind: 'section', id, label: `Preferências: ${label}`, chord: '', active: false });
  for (const c of src.plugins ?? []) all.push({ kind: 'plugin', id: `${c.plugin}/${c.id}`, label: `${c.title} — ${c.plugin}`, chord: '', active: false });
  for (const p of src.panels ?? []) all.push({ kind: 'panel', id: p.plugin, label: `${p.title} — ${p.plugin}`, chord: '', active: false });
  for (const a of src.catalog ?? []) all.push({ kind: 'catalog', id: `${a.kind}/${a.name}`, label: catalogLabel(a), chord: '', active: false });
  all.push({ kind: 'plugin', id: '', label: 'Plugins: recarregar', chord: '', active: false });

  if (!q.trim()) {
    const recent = src.recents.map((id) => all.find((i) => i.kind === 'action' && i.id === id)).filter((i): i is CommandItem => !!i);
    return [...recent, ...all.filter((i) => !recent.includes(i))];
  }
  return all
    .map((it) => ({ it, s: matchScore(q, it.label) }))
    .filter((x): x is { it: CommandItem; s: number } => x.s !== null)
    .sort((a, b) => a.s - b.s)
    .map((x) => x.it);
}

/** id na frente dos recentes, sem repetir, até MAX_RECENTS */
export function pushRecent(recents: string[], id: string): string[] {
  return [id, ...recents.filter((r) => r !== id)].slice(0, MAX_RECENTS);
}
