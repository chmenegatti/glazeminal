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
