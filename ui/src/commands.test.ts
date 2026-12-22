import { describe, expect, it } from 'vitest';
import { catalogMsg, commandItems, matchScore, pluginMsg, pushRecent, type CommandSources } from './commands';
import { DEFAULT_KEYS } from './keys';

const src = (over: Partial<CommandSources> = {}): CommandSources => ({
  keys: DEFAULT_KEYS, themes: ['dracula', 'nord'], activeTheme: 'nord',
  profiles: ['work'], activeProfile: 'work', recents: [], ...over,
});

describe('matchScore', () => {
  it('pontua início de palavra, meio e subsequência', () => {
    expect(matchScore('nova', 'Nova aba')).toBe(0);
    expect(matchScore('aba', 'Nova aba')).toBe(0);
    expect(matchScore('ov', 'Nova aba')).toBe(1);
    expect(matchScore('nva aba', 'Nova aba')).toBe(2);
    expect(matchScore('xyz', 'Nova aba')).toBeNull();
    expect(matchScore('', 'x')).toBe(0);
    expect(matchScore('preferencias', 'Preferências: Geral')).toBe(0);
  });
});

describe('commandItems', () => {
  it('sem filtro: ações, temas, perfis e seções, nessa ordem', () => {
    const it0 = commandItems(src(), '');
    expect(it0[0]).toMatchObject({ kind: 'action', id: 'new_tab', label: 'Nova aba', chord: 'Ctrl+Shift+T' });
    const ids = it0.map((i) => i.id);
    expect(ids).toContain('select_all');
    expect(ids).toContain('open_config');
    expect(ids).not.toContain('command_palette');
    const kinds = it0.map((i) => i.kind);
    const firstOf = (k: string) => kinds.indexOf(k as never);
    const lastOf = (k: string) => kinds.lastIndexOf(k as never);
    expect(lastOf('action')).toBeLessThan(firstOf('theme'));
    expect(lastOf('theme')).toBeLessThan(firstOf('profile'));
    expect(lastOf('profile')).toBeLessThan(firstOf('section'));
    expect(it0.filter((i) => i.kind === 'theme').map((i) => i.label)).toEqual(['Tema: dracula', 'Tema: nord']);
    expect(it0.filter((i) => i.kind === 'profile').map((i) => i.label)).toEqual(['Perfil: nenhum', 'Perfil: work']);
    expect(it0.find((i) => i.kind === 'section')?.label).toBe('Preferências: Geral');
    expect(it0.find((i) => i.id === 'open_config')?.chord).toBe('');
  });
  it('copiar saída do último comando, sem atalho padrão', () => {
    expect(commandItems(src(), '').find((i) => i.id === 'copy_output')).toMatchObject({ label: 'Copiar saída do último comando', chord: '' });
  });
  it('sem perfis, sem grupo de perfil', () => {
    expect(commandItems(src({ profiles: [], activeProfile: '' }), '').some((i) => i.kind === 'profile')).toBe(false);
  });
  it('marca tema e perfil em vigor', () => {
    const a = commandItems(src(), '').filter((i) => i.active).map((i) => i.label);
    expect(a).toEqual(['Tema: nord', 'Perfil: work']);
    const b = commandItems(src({ activeProfile: '' }), '').filter((i) => i.kind === 'profile' && i.active);
    expect(b.map((i) => i.label)).toEqual(['Perfil: nenhum']);
  });
  it('"drac" acha o tema', () => {
    expect(commandItems(src(), 'drac')[0]).toMatchObject({ kind: 'theme', id: 'dracula', label: 'Tema: dracula' });
  });
  it('recentes sobem só sem filtro, sem repetir', () => {
    const r = commandItems(src({ recents: ['zoom', 'split_right'] }), '');
    expect(r.slice(0, 2).map((i) => i.id)).toEqual(['zoom', 'split_right']);
    expect(r.filter((i) => i.id === 'zoom')).toHaveLength(1);
    const f = commandItems(src({ recents: ['zoom'] }), 'aba');
    expect(f[0].id).not.toBe('zoom');
  });
  it('ignora acento', () => {
    expect(commandItems(src(), 'aparencia').map((i) => i.label)).toContain('Preferências: Aparência');
  });
});

describe('pushRecent', () => {
  it('põe na frente, sem repetir, até 5', () => {
    expect(pushRecent(['a', 'b'], 'b')).toEqual(['b', 'a']);
    expect(pushRecent(['a', 'b', 'c', 'd', 'e'], 'f')).toEqual(['f', 'a', 'b', 'c', 'd']);
  });
});

describe('comandos de plugin', () => {
  const plugins = [{ plugin: 'fmt', id: 'json', title: 'Formatar JSON' }];
  it('aparecem com o nome do plugin, e o recarregar sempre', () => {
    const all = commandItems(src({ plugins }), '');
    const fj = all.find((i) => i.kind === 'plugin' && i.id === 'fmt/json');
    expect(fj?.label).toBe('Formatar JSON — fmt');
    expect(all.some((i) => i.kind === 'plugin' && i.label === 'Plugins: recarregar')).toBe(true);
    expect(commandItems(src({ plugins }), 'json')[0].id).toBe('fmt/json');
  });
  it('mensagem do item', () => {
    expect(pluginMsg('fmt/json')).toEqual({ t: 'plugin-cmd', name: 'fmt', text: 'json' });
    expect(pluginMsg('')).toEqual({ t: 'plugins-reload' });
  });
});

describe('painéis de plugin', () => {
  it('cada painel vira item "Título — plugin" do tipo panel', () => {
    const items = commandItems({ keys: {}, themes: [], activeTheme: '', profiles: [], activeProfile: '', recents: [],
      panels: [{ plugin: 'snippets', title: 'Snippets' }] }, 'snip');
    expect(items[0]).toMatchObject({ kind: 'panel', id: 'snippets', label: 'Snippets — snippets' });
  });
});

describe('catálogo', () => {
  it('itens do catálogo', () => {
    const items = commandItems(src({ catalog: [
      { kind: 'install', name: 'jq', description: 'Filtros jq sobre JSON' },
      { kind: 'update', name: 'fmt', from: '0.1.0', to: '0.2.0' },
      { kind: 'remove', name: 'fmt' }] }), '');
    const labels = items.filter((i) => i.kind === 'catalog').map((i) => i.label);
    expect(labels).toEqual(['Instalar plugin: jq — Filtros jq sobre JSON', 'Atualizar plugin: fmt (0.1.0 → 0.2.0)', 'Desinstalar plugin: fmt']);
    const last = items.filter((i) => i.kind === 'catalog' || i.label === 'Plugins: recarregar').map((i) => i.label);
    expect(last[last.length - 1]).toBe('Plugins: recarregar');
    expect(commandItems(src({ catalog: [{ kind: 'install', name: 'jq', description: 'x' }] }), 'instalar plugin: jq')[0].id).toBe('install/jq');
    expect(catalogMsg('remove/fmt')).toEqual({ t: 'plugin-catalog', name: 'fmt', text: 'remove' });
  });
});
