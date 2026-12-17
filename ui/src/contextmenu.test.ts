import { describe, expect, it } from 'vitest';
import { menuItems, nextIndex, rightClickOpensMenu, urlAt, urlSpan, type MenuItem, appMenuItems } from './contextmenu';
import { DEFAULT_KEYS } from './keys';
import { formatChord } from './help';

const ids = (items: MenuItem[]) => items.map((i) => (i === 'sep' ? '|' : i.id));
const item = (items: MenuItem[], id: string) => items.find((i) => i !== 'sep' && i.id === id) as Exclude<MenuItem, 'sep'>;

describe('menuItems', () => {
  it('copiar saída do comando só com shell integration', () => {
    const on = menuItems(DEFAULT_KEYS, { hasSelection: false, link: false, blocks: true });
    expect(ids(on).slice(0, 4)).toEqual(['copy', 'paste', 'select_all', 'copy_output_here']);
    expect(item(on, 'copy_output_here').label).toBe('Copiar saída do comando');
    expect(ids(menuItems(DEFAULT_KEYS, { hasSelection: false, link: false, blocks: false }))).not.toContain('copy_output_here');
  });
  it('recolher ou mostrar a saída conforme o bloco', () => {
    const col = menuItems(DEFAULT_KEYS, { hasSelection: false, link: false, blocks: true, fold: 'collapse' });
    expect(ids(col).slice(3, 5)).toEqual(['copy_output_here', 'fold']);
    expect(item(col, 'fold').label).toBe('Recolher saída');
    const exp = menuItems(DEFAULT_KEYS, { hasSelection: false, link: false, blocks: true, fold: 'expand' });
    expect(item(exp, 'fold').label).toBe('Mostrar saída');
    expect(ids(menuItems(DEFAULT_KEYS, { hasSelection: false, link: false, blocks: true }))).not.toContain('fold');
  });
  it('ordem do spec, sem recortar', () => {
    const all = menuItems(DEFAULT_KEYS, { hasSelection: true, link: true });
    expect(ids(all)).toEqual([
      'copy', 'paste', 'select_all', '|', 'open_link', 'copy_link', '|',
      'split_right', 'split_down', 'new_tab', 'close', '|',
      'search', 'hints', 'profile_switch', 'theme_switch', 'preferences', 'open_config', 'help',
    ]);
    expect(ids(all)).not.toContain('cut');
  });

  it('copiar desabilitado sem seleção', () => {
    expect(item(menuItems(DEFAULT_KEYS, { hasSelection: false, link: false }), 'copy').disabled).toBe(true);
    expect(item(menuItems(DEFAULT_KEYS, { hasSelection: true, link: false }), 'copy').disabled).toBeFalsy();
  });

  it('sem link: sem itens de link nem separador duplicado', () => {
    const got = ids(menuItems(DEFAULT_KEYS, { hasSelection: false, link: false }));
    expect(got).not.toContain('open_link');
    expect(got).not.toContain('copy_link');
    expect(got.join(',')).not.toContain('|,|');
  });

  it('mostra o primeiro atalho da config', () => {
    const items = menuItems({ ...DEFAULT_KEYS, split_right: ['ctrl+alt+r'], search: [] }, { hasSelection: false, link: false });
    expect(item(items, 'split_right').chord).toBe('Ctrl+Alt+R');
    expect(item(items, 'help').chord).toBe('F1');
    expect(item(items, 'preferences').chord).toBe('Ctrl+,');
    expect(item(items, 'profile_switch').chord).toBe('Ctrl+Shift+,');
    expect(item(items, 'search').chord).toBeUndefined();
    expect(item(items, 'select_all').chord).toBeUndefined();
  });
});

describe('rightClickOpensMenu', () => {
  it('botão direito abre; com app de mouse só com Shift', () => {
    expect(rightClickOpensMenu({ button: 2, shiftKey: false }, false)).toBe(true);
    expect(rightClickOpensMenu({ button: 2, shiftKey: false }, true)).toBe(false);
    expect(rightClickOpensMenu({ button: 2, shiftKey: true }, true)).toBe(true);
    expect(rightClickOpensMenu({ button: 0, shiftKey: false }, false)).toBe(false);
  });
});

describe('nextIndex', () => {
  const items = menuItems(DEFAULT_KEYS, { hasSelection: false, link: false });
  it('↓ pula separador e desabilitado, e dá a volta', () => {
    const first = nextIndex(items, -1, 1);
    expect(item([items[first]], (items[first] as { id: string }).id).id).toBe('paste'); // copiar desabilitado
    const sel = items.findIndex((i) => i !== 'sep' && i.id === 'select_all');
    expect((items[nextIndex(items, sel, 1)] as { id: string }).id).toBe('split_right');
    const last = items.length - 1;
    expect((items[nextIndex(items, last, 1)] as { id: string }).id).toBe('paste');
  });
  it('↑ do começo vai ao último', () => {
    expect((items[nextIndex(items, -1, -1)] as { id: string }).id).toBe('help');
  });
});

describe('urlAt', () => {
  it('acha a URL solta sob a coluna', () => {
    const row = 'veja https://x.test/a?b=1 e mailto:eu@x.test';
    expect(urlAt(row, 8)).toBe(true);
    expect(urlAt(row, 2)).toBe(false);
    expect(urlAt(row, 40)).toBe(true);
    expect(urlAt('', 0)).toBe(false);
  });
});

describe('appMenuItems', () => {
  it('opções da janela na ordem, sem o que tem botão próprio', () => {
    const items = appMenuItems({});
    expect(items.map((i) => (i === 'sep' ? 'sep' : i.id))).toEqual(
      ['player', 'sep', 'profile_switch', 'theme_switch', 'preferences', 'open_config', 'sep', 'hints', 'help', 'about']);
    expect(items.filter((i) => i !== 'sep').map((i) => (i as { label: string }).label)).toEqual(
      ['Player', 'Perfil…', 'Tema…', 'Preferências…', 'Abrir configuração…', 'Hints', 'Ajuda', 'Sobre']);
  });

  it('Sobre avisa quando há versão nova', () => {
    const about = (items: MenuItem[]) => items.find((i) => i !== 'sep' && i.id === 'about') as { label: string };
    expect(about(appMenuItems({})).label).toBe('Sobre');
    expect(about(appMenuItems({}, true)).label).toBe('Sobre · nova versão');
  });

  it('Sobre não entra no menu do botão direito', () => {
    expect(menuItems({}, { hasSelection: false, link: false }).some((i) => i !== 'sep' && i.id === 'about')).toBe(false);
  });

  it('mostra o atalho configurado', () => {
    const it2 = appMenuItems({ preferences: ['ctrl+comma'] }).find((i) => i !== 'sep' && i.id === 'preferences');
    expect(it2).toMatchObject({ chord: formatChord('ctrl+comma') });
  });
});

describe('urlSpan', () => {
  const row = 'Painel em http://127.0.0.1:4242  (Ctrl+C para sair)';
  it('colunas da URL sob o mouse', () => {
    expect(urlSpan(row, 10)).toEqual({ start: 10, end: 31 });
    expect(urlSpan(row, 30)).toEqual({ start: 10, end: 31 });
  });
  it('fora da URL, nada', () => {
    expect(urlSpan(row, 9)).toBeNull();
    expect(urlSpan(row, 31)).toBeNull();
  });
  it('conta caracteres, não unidades UTF-16', () => {
    expect(urlSpan('😀 https://a.b', 2)).toEqual({ start: 2, end: 13 });
  });
});
