// Modelo da tela de preferências: os campos, a busca e a conversão do que
// a pessoa digita. Tudo puro (a camada visual fica em prefsview.ts).

export type Control =
  | { kind: 'text' }
  | { kind: 'number'; min: number; max: number; step: number }
  | { kind: 'slider'; min: number; max: number; step: number }
  | { kind: 'toggle' }
  | { kind: 'choice'; options: [value: string, label: string][] }
  | { kind: 'theme' }
  | { kind: 'font' }
  | { kind: 'lines' }; // área de texto, uma entrada por linha

export type SectionId = 'geral' | 'aparencia' | 'perfis' | 'atalhos';

export interface FieldSpec {
  key: string;
  section: SectionId;
  label: string;
  desc: string;
  control: Control;
  newPanesOnly?: boolean;
}

export const SECTIONS: [id: SectionId, label: string][] = [['geral', 'Geral'], ['aparencia', 'Aparência'], ['perfis', 'Perfis'], ['atalhos', 'Atalhos']];

/** Os campos, na ordem de config.PrefKeys no Go. */
export const FIELDS: FieldSpec[] = [
  { key: 'shell', section: 'geral', label: 'Shell', desc: 'Comando de cada painel novo. Vazio = $SHELL -l.', control: { kind: 'text' }, newPanesOnly: true },
  { key: 'scrollback', section: 'geral', label: 'Linhas de histórico', desc: 'Quantas linhas cada painel guarda para rolar (100 a 1 000 000).', control: { kind: 'number', min: 100, max: 1_000_000, step: 100 }, newPanesOnly: true },
  { key: 'shell_integration', section: 'geral', label: 'Shell integration', desc: 'Marcas de prompt e comando em bash, zsh e fish: pular entre prompts, avisos de comando longo.', control: { kind: 'toggle' }, newPanesOnly: true },
  { key: 'notify_after', section: 'geral', label: 'Avisar comando longo após (s)', desc: 'Notifica quando um comando que durou isso termina fora de vista. 0 = nunca.', control: { kind: 'number', min: 0, max: 86_400, step: 1 } },
  { key: 'restore_session', section: 'geral', label: 'Restaurar sessão ao abrir', desc: 'Reabre abas, divisões e o diretório de cada painel da última vez.', control: { kind: 'toggle' } },
  { key: 'check_updates', section: 'geral', label: 'Verificar atualizações ao abrir', desc: 'Consulta o GitHub no máximo uma vez por dia e avisa se houver versão nova. Não baixa nada.', control: { kind: 'toggle' } },
  { key: 'theme.name', section: 'aparencia', label: 'Tema', desc: 'Cores do terminal. Temas próprios ficam em ~/.config/glazeminal/themes.', control: { kind: 'theme' } },
  { key: 'font.family', section: 'aparencia', label: 'Fonte', desc: 'Família da fonte. Vazio = pilha padrão (JetBrains Mono, DejaVu Sans Mono…).', control: { kind: 'font' } },
  { key: 'font.size', section: 'aparencia', label: 'Tamanho', desc: 'Tamanho da fonte em px (6 a 72). Ctrl+= e Ctrl+- partem daqui.', control: { kind: 'number', min: 6, max: 72, step: 0.5 } },
  { key: 'font.line_height', section: 'aparencia', label: 'Altura da linha', desc: 'Espaço entre linhas, em múltiplos do tamanho (0,8 a 3).', control: { kind: 'slider', min: 0.8, max: 3, step: 0.05 } },
  { key: 'font.ligatures', section: 'aparencia', label: 'Ligaduras', desc: 'Junta sequências como -> e != num símbolo, em fontes que têm ligaduras.', control: { kind: 'toggle' } },
  { key: 'font.padding', section: 'aparencia', label: 'Espaço interno', desc: 'Margem em px em volta dos painéis (0 a 100).', control: { kind: 'number', min: 0, max: 100, step: 1 } },
  { key: 'cursor.style', section: 'aparencia', label: 'Cursor', desc: 'Forma do cursor quando o programa não escolhe outra.', control: { kind: 'choice', options: [['block', 'Bloco'], ['underline', 'Sublinhado'], ['bar', 'Barra']] } },
  { key: 'cursor.blink', section: 'aparencia', label: 'Cursor piscando', desc: 'O cursor pisca quando o programa não diz o contrário.', control: { kind: 'toggle' } },
];

/** minúsculas e sem acentos, para a busca */
export function normalize(s: string): string {
  return s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase();
}

/** campos cujo rótulo, descrição ou chave TOML contém q (sem acento/caixa) */
export function filterFields(fields: FieldSpec[], q: string): FieldSpec[] {
  const n = normalize(q.trim());
  if (!n) return fields;
  return fields.filter((f) => normalize(`${f.label}\n${f.desc}\n${f.key}`).includes(n));
}

/** valor a mandar ao Go, ou null se inválido aqui (não manda) */
export function coerce(spec: FieldSpec, raw: string | boolean): string | number | boolean | null {
  const c = spec.control;
  switch (c.kind) {
    case 'toggle':
      return typeof raw === 'boolean' ? raw : null;
    case 'number':
    case 'slider': {
      if (typeof raw !== 'string') return null;
      const t = raw.trim().replace(',', '.');
      if (!/^-?\d+(\.\d+)?$/.test(t)) return null;
      const v = Number(t);
      if (Number.isInteger(c.step) && !Number.isInteger(v)) return null;
      return v;
    }
    case 'choice':
      return typeof raw === 'string' && c.options.some(([v]) => v === raw) ? raw : null;
    default:
      return typeof raw === 'string' ? raw : null;
  }
}

/** tamanho aplicado depois de uma config nova: o zoom da sessão fica, a
 * menos que o font.size do arquivo tenha mudado. Sem base anterior (a
 * primeira config) vale o font.size: o teclado ainda está no tamanho padrão */
export function keepZoom(prevBase: number | undefined, newBase: number, current: number): number {
  return prevBase === newBase ? current : newBase;
}

/** Chaves de um perfil, na ordem de config.ProfileKeys no Go. */
export const PROFILE_KEYS = ['shell', 'cwd', 'env', 'scrollback', 'theme.name', 'font.family', 'font.size', 'font.line_height', 'font.ligatures'];

/** campos que só existem no perfil */
const PROFILE_ONLY: Record<string, FieldSpec> = {
  cwd: { section: 'perfis', key: 'cwd', label: 'Diretório', desc: 'Diretório das abas novas. Aceita ~.', control: { kind: 'text' }, newPanesOnly: true },
  env: { section: 'perfis', key: 'env', label: 'Variáveis de ambiente', desc: 'Uma por linha: NOME=valor.', control: { kind: 'lines' }, newPanesOnly: true },
};

/** Os campos do editor de perfil: os da tela reaproveitados, mais cwd e env. */
export const PROFILE_FIELDS: FieldSpec[] = PROFILE_KEYS.map((k) => {
  const f = FIELDS.find((x) => x.key === k) ?? PROFILE_ONLY[k];
  return { ...f, section: 'perfis' };
});

/** env digitado (uma variável por linha) → lista, ou null se alguma linha
 * não tem a forma NOME=valor */
export function parseEnv(text: string): string[] | null {
  const out: string[] = [];
  for (const line of text.split('\n')) {
    const t = line.trim();
    if (!t) continue;
    if (t.indexOf('=') <= 0) return null;
    out.push(t);
  }
  return out;
}

export function formatEnv(v: string[]): string {
  return v.join('\n');
}

/** mesmas regras de config.ValidProfileName */
export function validProfileName(s: string): boolean {
  const n = [...s].length;
  if (n === 0 || n > 40 || s[0] === ' ' || s[0] === '.') return false;
  return /^[\p{L}\p{N} \-_()]+$/u.test(s);
}
