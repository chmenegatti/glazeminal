// @vitest-environment happy-dom
// Prévia de tema na galeria das preferências (hover).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { PrefsView, type PrefsMsg } from './prefsview';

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
