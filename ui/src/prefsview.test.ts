// @vitest-environment happy-dom
// Prévia de tema na galeria das preferências (hover).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { showNotice } from './notice';

vi.mock('./notice', () => ({ showNotice: vi.fn() }));
import { PrefsView, type PrefsMsg } from './prefsview';
import { DEFAULT_KEYS } from './keys';

const th = (name: string) => ({ name, title: name, fg: 0xffffff, bg: 0, cursor: 0, selection: 0, ansi: [], user: false });

const msg: PrefsMsg = {
  state: {
    fields: [{ key: 'theme.name', inFile: true, file: 'dracula', effective: 'dracula', default: 'dracula' }],
    themes: [th('dracula'), th('gruvbox'), th('nord')],
    path: '',
  },
  fonts: { mono: null, all: null, ok: false },
};

describe('PrefsView: galeria de temas', () => {
  let sent: Record<string, unknown>[];
  let v: PrefsView;
  const previews = () => sent.filter((m) => m.t === 'theme-preview').map((m) => m.name);
  const card = (name: string) =>
    [...document.querySelectorAll<HTMLElement>('.prefs-theme')].find((b) => b.textContent?.includes(name))!;
  const grid = () => document.querySelector<HTMLElement>('.prefs-themes')!;
  const search = (q: string) => {
    const s = document.querySelector<HTMLInputElement>('.prefs-search')!;
    s.value = q;
    s.dispatchEvent(new Event('input'));
  };

  beforeEach(() => {
    vi.useFakeTimers();
    sent = [];
    v = new PrefsView((m) => sent.push(m as Record<string, unknown>), () => ({}), () => {});
    v.open('aparencia');
    v.update(msg);
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); vi.useRealTimers(); });

  it('passar o mouse faz prévia; sair da grade volta ao tema da config', () => {
    card('nord').dispatchEvent(new MouseEvent('mouseenter'));
    grid().dispatchEvent(new MouseEvent('mouseleave'));
    expect(previews()).toEqual(['nord', '']);
  });

  it('fechar com um tema em prévia volta ao tema da config', () => {
    card('nord').dispatchEvent(new MouseEvent('mouseenter'));
    v.close();
    expect(previews()).toEqual(['nord', '']);
  });

  it('clicar e sair logo não volta ao tema antigo antes da recarga', () => {
    card('nord').dispatchEvent(new MouseEvent('mouseenter'));
    card('nord').dispatchEvent(new MouseEvent('click'));
    grid().dispatchEvent(new MouseEvent('mouseleave'));
    expect(previews()).toEqual(['nord']);
    vi.advanceTimersByTime(500);
    expect(previews()).toEqual(['nord', '']); // a config já recarregou: "" pinta o tema novo
  });

  it('voltar à grade depois do clique cancela a volta atrasada', () => {
    card('nord').dispatchEvent(new MouseEvent('mouseenter'));
    card('nord').dispatchEvent(new MouseEvent('click'));
    grid().dispatchEvent(new MouseEvent('mouseleave'));
    card('gruvbox').dispatchEvent(new MouseEvent('mouseenter'));
    vi.advanceTimersByTime(500);
    expect(previews()).toEqual(['nord', 'gruvbox']);
  });

  it('a busca que esconde a grade encerra a prévia', () => {
    card('nord').dispatchEvent(new MouseEvent('mouseenter'));
    search('fonte');
    expect(grid()).toBeNull();
    expect(previews()).toEqual(['nord', '']);
  });
});

describe('PrefsView: editor de cores', () => {
  let sent: Record<string, unknown>[];
  let v: PrefsView;
  const full = (name: string, user = false) => ({
    name, title: name[0].toUpperCase() + name.slice(1), fg: 0xffffff, bg: 0x101010, cursor: 0xffffff, selection: 0x333333,
    ansi: Array.from({ length: 16 }, (_, i) => i), user,
  });
  const state = (active = 'dracula', extra: Partial<PrefsMsg> = {}): PrefsMsg => ({
    state: {
      fields: [{ key: 'theme.name', inFile: true, file: active, effective: active, default: 'glazeminal' }],
      themes: [full('dracula'), full('meu', true), full('nord')],
      path: '',
      profiles: [{ name: 'p', fields: [{ key: 'theme.name', inFile: false, effective: 'dracula', default: 'dracula' }] }],
    },
    fonts: { mono: null, all: null, ok: false },
    ...extra,
  });
  const editBtn = () => document.querySelector<HTMLButtonElement>('.prefs-theme-edit');
  const editor = () => document.querySelector<HTMLElement>('.theme-editor');
  const search = (q: string) => {
    const s = document.querySelector<HTMLInputElement>('.prefs-search')!;
    s.value = q;
    s.dispatchEvent(new Event('input'));
  };

  beforeEach(() => {
    sent = [];
    v = new PrefsView((m) => sent.push(m as Record<string, unknown>), () => ({}), () => {});
    v.open('aparencia');
    v.update(state());
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); });

  it('botão abaixo da galeria: cópia de tema de fábrica, editar tema próprio', () => {
    expect(editBtn()!.textContent).toBe('Editar cópia…');
    v.update(state('meu'));
    expect(editBtn()!.textContent).toBe('Editar');
  });

  it('abre o editor no lugar da galeria, com o tema em vigor', () => {
    editBtn()!.click();
    expect(document.querySelector('.prefs-themes')).toBeNull();
    expect(editor()).not.toBeNull();
    expect(document.querySelector<HTMLInputElement>('.te-name-input')!.value).toBe('Dracula (cópia)');
  });

  it('fechar as preferências com o editor aberto volta ao tema', () => {
    editBtn()!.click();
    v.close();
    expect(sent.at(-1)).toEqual({ t: 'theme-preview', name: '' });
    expect(editor()).toBeNull();
  });

  it('recarga da config não fecha nem zera o editor', () => {
    editBtn()!.click();
    const el = editor();
    const n = document.querySelector<HTMLInputElement>('.te-name-input')!;
    n.value = 'Outro';
    v.update(state());
    expect(editor()).toBe(el);
    expect(document.querySelector<HTMLInputElement>('.te-name-input')!.value).toBe('Outro');
  });

  it('busca que esconde a linha e volta mantém o mesmo editor', () => {
    editBtn()!.click();
    const el = editor();
    search('fonte');
    expect(editor()).toBeNull();
    search('');
    expect(editor()).toBe(el);
  });

  it('gravou: fecha sem voltar ao tema antigo; recusou: fica aberto com o aviso', () => {
    editBtn()!.click();
    document.querySelector<HTMLButtonElement>('.te-save')!.click();
    v.update(state('dracula', { warning: { key: 'theme.edit', text: 'x' }, reply: 'theme-save' }));
    expect(editor()).not.toBeNull();
    expect(document.querySelector('.te-warn')!.textContent).toBe('x');
    document.querySelector<HTMLButtonElement>('.te-save')!.click();
    sent = [];
    v.update(state('dracula-copia', { reply: 'theme-save' }));
    expect(editor()).toBeNull();
    expect(sent.filter((m) => m.t === 'theme-preview')).toEqual([]);
    expect(document.querySelector('.prefs-themes')).not.toBeNull();
  });

  it('resposta que não é do theme-save não resolve a gravação', () => {
    editBtn()!.click();
    document.querySelector<HTMLButtonElement>('.te-save')!.click();
    v.update(state());
    expect(editor()).not.toBeNull();
    v.update(state('dracula', { warning: { key: 'theme.edit', text: 'tema "x" já existe' }, reply: 'theme-save' }));
    expect(document.querySelector('.te-warn')!.textContent).toBe('tema "x" já existe');
  });

  it('gravou sem ativar: fecha e o aviso vai para a linha do tema', () => {
    editBtn()!.click();
    document.querySelector<HTMLButtonElement>('.te-save')!.click();
    v.update(state('dracula', { warning: { key: 'theme.name', text: 'gravado como "x", mas não ativado: y' }, reply: 'theme-save' }));
    expect(editor()).toBeNull();
    expect(document.querySelector('.prefs-warn')!.textContent).toContain('não ativado');
  });

  it('sair da galeria de um perfil devolve a prévia do editor', () => {
    editBtn()!.click();
    const hx = document.querySelector<HTMLInputElement>('[data-key="bg"] .te-hex')!;
    hx.value = '#123456';
    hx.dispatchEvent(new Event('input'));
    v.open('perfis');
    const card = document.querySelector<HTMLElement>('.prefs-theme')!;
    card.dispatchEvent(new MouseEvent('mouseenter'));
    document.querySelector<HTMLElement>('.prefs-themes')!.dispatchEvent(new MouseEvent('mouseleave'));
    const last = sent.filter((m) => m.t === 'theme-preview').at(-1)!;
    expect((last.colors as { bg: number } | undefined)?.bg).toBe(0x123456);
  });

  it('fechar o editor devolve o foco ao botão', () => {
    editBtn()!.click();
    document.querySelector<HTMLButtonElement>('.te-cancel')!.click();
    expect(document.activeElement).toBe(editBtn());
    editBtn()!.click();
    document.querySelector<HTMLButtonElement>('.te-save')!.click();
    v.update(state('dracula', { reply: 'theme-save' }));
    expect(document.activeElement).toBe(editBtn());
  });

  it('editor de perfil não tem o botão', () => {
    v.open('perfis');
    expect(document.querySelector('.prefs-themes')).not.toBeNull();
    expect(editBtn()).toBeNull();
  });

  it('amostras com 8 pontos', () => {
    expect(document.querySelector('.prefs-theme .prefs-dots')!.children.length).toBe(8);
  });
});

describe('PrefsView: importar e exportar', () => {
  let sent: Record<string, unknown>[];
  let v: PrefsView;
  const full = (name: string) => ({
    name, title: name, fg: 0xffffff, bg: 0x101010, cursor: 0xffffff, selection: 0x333333,
    ansi: Array.from({ length: 16 }, (_, i) => i), user: false,
  });
  const state = (files: boolean): PrefsMsg => ({
    state: {
      fields: [{ key: 'theme.name', inFile: true, file: 'nord', effective: 'nord', default: 'glazeminal' }],
      themes: [full('nord')], path: '',
    },
    fonts: { mono: null, all: null, ok: false },
    files,
  });
  const btn = (label: string) =>
    [...document.querySelectorAll<HTMLButtonElement>('.prefs-theme-actions button')].find((b) => b.textContent === label);
  const colors = { fg: 0xf8f8f2, bg: 0x282a36, cursor: 0xf8f8f2, selection: 0x44475a, ansi: Array.from({ length: 16 }, () => 1) };

  beforeEach(() => {
    sent = [];
    vi.mocked(showNotice).mockClear();
    v = new PrefsView((m) => sent.push(m as Record<string, unknown>), () => ({}), () => {});
    v.open('aparencia');
    v.update(state(true));
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); });

  it('três botões abaixo da galeria; sem diálogo, sem importar arquivo', () => {
    expect(btn('Importar arquivo…')).toBeDefined();
    expect(btn('Colar tema…')).toBeDefined();
    expect(btn('Exportar…')).toBeDefined();
    v.update(state(false));
    expect(btn('Importar arquivo…')).toBeUndefined();
    expect(btn('Colar tema…')).toBeDefined();
  });

  it('importar arquivo e exportar mandam as mensagens', () => {
    btn('Importar arquivo…')!.click();
    btn('Exportar…')!.click();
    expect(sent.slice(-2)).toEqual([{ t: 'theme-import' }, { t: 'theme-export' }]);
  });

  it('colar tema: campo com Importar e Cancelar', () => {
    btn('Colar tema…')!.click();
    const ta = document.querySelector<HTMLTextAreaElement>('textarea.prefs-paste')!;
    ta.value = 'palette = 0=#000000';
    document.querySelector<HTMLButtonElement>('.prefs-paste-ok')!.click();
    expect(sent.at(-1)).toEqual({ t: 'theme-import', text: 'palette = 0=#000000' });
    document.querySelector<HTMLButtonElement>('.prefs-paste-cancel')!.click();
    expect(document.querySelector('textarea.prefs-paste')).toBeNull();
  });

  it('importou: abre o editor com o nome e faz a prévia', () => {
    v.importResult({ t: 'theme-import', name: 'Dracula', colors });
    expect(document.querySelector<HTMLInputElement>('.te-name-input')!.value).toBe('Dracula');
    expect(sent.at(-1)).toEqual({ t: 'theme-preview', colors });
  });

  it('segunda importação substitui o editor', () => {
    v.importResult({ t: 'theme-import', name: 'A', colors });
    sent = [];
    v.importResult({ t: 'theme-import', name: 'B', colors: { ...colors, bg: 1 } });
    expect(document.querySelectorAll('.theme-editor')).toHaveLength(1);
    expect(document.querySelector<HTMLInputElement>('.te-name-input')!.value).toBe('B');
    expect(sent).toEqual([{ t: 'theme-preview', colors: { ...colors, bg: 1 } }]);
  });

  it('erro na importação aparece na linha do tema; cancelado não muda nada', () => {
    v.importResult({ t: 'theme-import', error: 'formato não reconhecido' });
    expect(document.querySelector('.prefs-warn')!.textContent).toBe('formato não reconhecido');
    v.importResult({ t: 'theme-import', cancelled: true });
    expect(document.querySelector('.theme-editor')).toBeNull();
  });

  it('exportou: aviso no canto; sem diálogo, copia; erro na linha', async () => {
    v.exportResult({ t: 'theme-export', path: '/x/nord.toml' });
    expect(showNotice).toHaveBeenLastCalledWith('Tema exportado em /x/nord.toml');
    const writeText = vi.fn(() => Promise.resolve());
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    v.exportResult({ t: 'theme-export', text: 'name = "Nord"' });
    await Promise.resolve();
    expect(writeText).toHaveBeenCalledWith('name = "Nord"');
    await Promise.resolve();
    expect(showNotice).toHaveBeenLastCalledWith('Tema copiado');
    v.exportResult({ t: 'theme-export', error: 'permissão negada' });
    expect(document.querySelector('.prefs-warn')!.textContent).toBe('permissão negada');
  });
});

describe('PrefsView: atalhos', () => {
  let sent: Record<string, unknown>[];
  let v: PrefsView;
  const keyState = (over: Record<string, string[]> = {}, inFile: string[] = []) =>
    Object.keys(DEFAULT_KEYS).sort().map((action) => ({
      action, keys: over[action] ?? DEFAULT_KEYS[action], default: DEFAULT_KEYS[action], inFile: inFile.includes(action),
    }));
  const kmsg = (over?: Record<string, string[]>, inFile?: string[], warning?: PrefsMsg['warning']): PrefsMsg => ({
    state: { fields: [], themes: [], path: '', keys: keyState(over, inFile) },
    fonts: { mono: [], all: [], ok: true },
    warning,
  });
  const row = (a: string) => document.querySelector<HTMLElement>(`.keys-row[data-action="${a}"]`)!;
  const keysSent = () => sent.filter((m) => m.t === 'keys-set').map((m) => m.keys);
  const press = (init: KeyboardEventInit) => {
    const e = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init });
    (document.activeElement ?? document.body).dispatchEvent(e);
    return e;
  };
  const btn = (root: ParentNode, text: string) =>
    [...root.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent === text)!;

  beforeEach(() => {
    sent = [];
    v = new PrefsView((m) => sent.push(m as Record<string, unknown>), () => ({}), () => {});
    v.open('atalhos');
    v.update(kmsg());
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); });

  it('mostra grupos e etiquetas', () => {
    expect(document.querySelector('.prefs-body')!.textContent).toContain('Nova aba');
    expect(row('new_tab').textContent).toContain('Ctrl+Shift+T');
  });

  it('× remove a tecla', () => {
    row('split_right').querySelector<HTMLButtonElement>('[aria-label="Remover Ctrl+Alt+R"]')!.click();
    expect(keysSent()).toEqual([{ split_right: ['ctrl+shift+e'] }]);
  });

  it('captura grava tecla livre', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    expect(row('zoom').textContent).toContain('Pressione o atalho');
    const e = press({ key: 'F9', code: 'F9', ctrlKey: true, shiftKey: true });
    expect(e.defaultPrevented).toBe(true);
    expect(keysSent()).toEqual([{ zoom: ['ctrl+shift+x', 'ctrl+shift+f9'] }]);
  });

  it('captura com conflito pergunta', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'F', code: 'KeyF', ctrlKey: true, shiftKey: true });
    expect(keysSent()).toEqual([]);
    expect(row('zoom').textContent).toContain('Já usado em Buscar no histórico');
    btn(row('zoom'), 'Substituir').click();
    expect(keysSent()).toEqual([{ zoom: ['ctrl+shift+x', 'ctrl+shift+f'], search: [] }]);
  });

  it('captura reservada avisa', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'c', code: 'KeyC', ctrlKey: true });
    expect(keysSent()).toEqual([]);
    expect(row('zoom').textContent).toContain('deixam de receber Ctrl+C');
    btn(row('zoom'), 'Usar mesmo assim').click();
    expect(keysSent()).toEqual([{ zoom: ['ctrl+shift+x', 'ctrl+c'] }]);
  });

  it('captura: Esc e fechar não gravam', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'Escape', code: 'Escape' });
    expect(v.isOpen).toBe(true); // Esc da captura não fecha a tela
    expect(row('zoom').textContent).not.toContain('Pressione');
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    document.querySelector<HTMLButtonElement>('.prefs-sec[data-sec="geral"]')!.click();
    press({ key: 'F9', code: 'F9' });
    v.open('atalhos');
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    v.close();
    press({ key: 'F9', code: 'F9' });
    expect(keysSent()).toEqual([]);
  });

  it('só modificador não termina', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'Control', code: 'ControlLeft', ctrlKey: true });
    expect(row('zoom').textContent).toContain('Pressione o atalho');
    expect(keysSent()).toEqual([]);
  });

  it('restaurar e restaurar todos', () => {
    expect(row('search').querySelector('.keys-restore')).toBeNull();
    v.update(kmsg({ zoom: ['f11'] }, ['zoom']));
    row('zoom').querySelector<HTMLButtonElement>('.keys-restore')!.click();
    expect(keysSent()).toEqual([{ zoom: null }]);
    document.querySelector<HTMLButtonElement>('.keys-restore-all')!.click();
    expect(keysSent()).toHaveLength(1); // pede confirmação antes
    expect(document.querySelector('.prefs-body')!.textContent).toContain('Apagar todas as personalizações de atalho?');
    btn(document, 'Sim').click();
    expect(keysSent()).toEqual([{ zoom: null }, { zoom: null }]);
  });

  it('restaurar todos fica desabilitado sem personalização', () => {
    expect(document.querySelector<HTMLButtonElement>('.keys-restore-all')!.disabled).toBe(true);
  });

  it('aviso keys na linha', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'F9', code: 'F9' });
    v.update(kmsg(undefined, undefined, { key: 'keys', text: 'X deu ruim' }));
    expect(row('zoom').querySelector('.prefs-warn')!.textContent).toBe('X deu ruim');
  });

  it('aviso de leitura da ação na linha', () => {
    const m = kmsg({ sync: [] }, ['sync']);
    m.state.keys!.find((k) => k.action === 'sync')!.warning = 'tecla ruim';
    v.update(m);
    expect(row('sync').querySelector('.prefs-warn')!.textContent).toBe('tecla ruim');
  });

  it('busca acha atalho por tecla e rótulo', () => {
    v.open('geral');
    const s = document.querySelector<HTMLInputElement>('.prefs-search')!;
    s.value = 'ctrl+shift+f';
    s.dispatchEvent(new Event('input'));
    expect(row('search')).not.toBeNull();
    s.value = 'buscar no';
    s.dispatchEvent(new Event('input'));
    expect(row('search')).not.toBeNull();
  });
});

describe('PrefsView: atalhos, foco e Esc', () => {
  let sent: Record<string, unknown>[];
  let v: PrefsView;
  const keyState = (over: Record<string, string[]> = {}) =>
    Object.keys(DEFAULT_KEYS).sort().map((action) => ({
      action, keys: over[action] ?? DEFAULT_KEYS[action], default: DEFAULT_KEYS[action], inFile: action in over,
    }));
  const kmsg = (over?: Record<string, string[]>, error?: string): PrefsMsg => ({
    state: { fields: [], themes: [], path: '', keys: keyState(over), error },
    fonts: { mono: [], all: [], ok: true },
  });
  const row = (a: string) => document.querySelector<HTMLElement>(`.keys-row[data-action="${a}"]`)!;
  const keysSent = () => sent.filter((m) => m.t === 'keys-set');
  const press = (init: KeyboardEventInit) =>
    (document.activeElement ?? document.body).dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init }));

  beforeEach(() => {
    sent = [];
    v = new PrefsView((m) => sent.push(m as Record<string, unknown>), () => ({}), () => {});
    v.open('atalhos');
    v.update(kmsg());
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); });

  it('depois da resposta o foco fica na tela e Esc fecha', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.focus();
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'F9', code: 'F9', ctrlKey: true, shiftKey: true });
    v.update(kmsg({ zoom: ['ctrl+shift+x', 'ctrl+shift+f9'] }));
    expect(document.activeElement).not.toBe(document.body);
    press({ key: 'Escape', code: 'Escape' });
    expect(v.isOpen).toBe(false);
  });

  it('× mantém o foco na linha', () => {
    const x = row('split_right').querySelector<HTMLButtonElement>('[aria-label="Remover Ctrl+Alt+R"]')!;
    x.focus();
    x.click();
    v.update(kmsg({ split_right: ['ctrl+shift+e'] }));
    expect(row('split_right').contains(document.activeElement)).toBe(true);
  });

  it('Esc na pergunta cancela sem fechar', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.focus();
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    press({ key: 'F', code: 'KeyF', ctrlKey: true, shiftKey: true });
    expect(row('zoom').contains(document.activeElement)).toBe(true);
    press({ key: 'Escape', code: 'Escape' });
    expect(v.isOpen).toBe(true);
    expect(row('zoom').textContent).not.toContain('Já usado');
    expect(keysSent()).toEqual([]);
  });

  it('config quebrada no meio da captura encerra a captura', () => {
    row('zoom').querySelector<HTMLButtonElement>('.keys-add')!.click();
    v.update(kmsg(undefined, 'erro de sintaxe'));
    const e = new KeyboardEvent('keydown', { key: 'F9', code: 'F9', bubbles: true, cancelable: true });
    document.body.dispatchEvent(e);
    expect(e.defaultPrevented).toBe(false);
    expect(keysSent()).toEqual([]);
  });
});
