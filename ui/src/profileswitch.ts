// Modelo da lista de troca de perfil (Ctrl+Shift+,): itens e seleção.
import { normalize } from './prefs';

export type SwitchItem = { kind: 'none' | 'profile' | 'create'; name: string; label: string; active: boolean };

/** "Sem perfil" + perfis (na ordem recebida), filtrados por q sem acento
 * nem maiúsculas; sem perfis e sem filtro, oferece "Criar perfil…". */
export function switchItems(profiles: string[], active: string, q: string): SwitchItem[] {
  const all: SwitchItem[] = [{ kind: 'none', name: '', label: 'Sem perfil', active: active === '' }];
  for (const p of profiles) all.push({ kind: 'profile', name: p, label: p, active: p === active });
  const n = normalize(q.trim());
  const out = n ? all.filter((i) => normalize(i.label).includes(n)) : all;
  if (profiles.length === 0 && !n) out.push({ kind: 'create', name: '', label: 'Criar perfil…', active: false });
  return out;
}

/** move a seleção circularmente numa lista de n itens */
export function moveSel(i: number, delta: number, n: number): number {
  if (n <= 0) return 0;
  return (((i + delta) % n) + n) % n;
}

/** perfil ativo para a lista: o nome no disco, senão o escrito no
 * config.toml (sumido ou quebrado), para "Sem perfil" poder limpá-lo */
export function activeOf(profile: string, configured: string): string {
  return profile || configured || '';
}
