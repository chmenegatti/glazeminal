import { describe, expect, it, vi } from 'vitest';
import { SearchController } from './search';

const setup = () => {
  const sent: object[] = [];
  const c = new SearchController((m) => sent.push(m));
  return { c, sent };
};

describe('SearchController', () => {
  it('digitar busca com debounce', () => {
    vi.useFakeTimers();
    const { c, sent } = setup();
    c.input('a');
    c.input('ab');
    expect(sent).toEqual([]);
    vi.advanceTimersByTime(150);
    expect(sent).toEqual([{ t: 'search', text: 'ab', delta: 0 }]);
    vi.useRealTimers();
  });
  it('texto vazio limpa em vez de buscar', () => {
    vi.useFakeTimers();
    const { c, sent } = setup();
    c.input('');
    vi.advanceTimersByTime(150);
    expect(sent).toEqual([{ t: 'search-clear' }]);
    vi.useRealTimers();
  });
  it('Enter e Shift+Enter navegam; Enter com busca pendente busca antes', () => {
    vi.useFakeTimers();
    const { c, sent } = setup();
    c.input('x');
    expect(c.key({ key: 'Enter', shiftKey: false })).toBe('keep');
    expect(sent).toEqual([{ t: 'search', text: 'x', delta: 0 }]);
    c.key({ key: 'Enter', shiftKey: false });
    c.key({ key: 'Enter', shiftKey: true });
    expect(sent.slice(1)).toEqual([{ t: 'search', delta: 1 }, { t: 'search', delta: -1 }]);
    vi.advanceTimersByTime(500);
    expect(sent.length).toBe(3);
    vi.useRealTimers();
  });
  it('Esc limpa e fecha', () => {
    const { c, sent } = setup();
    expect(c.key({ key: 'Escape', shiftKey: false })).toBe('close');
    expect(sent).toEqual([{ t: 'search-clear' }]);
  });
  it('dismiss (botão ×) limpa e descarta o texto pendente', () => {
    vi.useFakeTimers();
    const { c, sent } = setup();
    c.input('abc');
    c.dismiss();
    vi.advanceTimersByTime(500);
    expect(sent).toEqual([{ t: 'search-clear' }]);
    vi.useRealTimers();
  });
  it('rótulo de contagem e erro', () => {
    const { c } = setup();
    expect(c.label({ count: 17, index: 3 })).toBe('3/17');
    expect(c.label({ count: 0, index: 0 })).toBe('sem ocorrências');
    expect(c.label({ count: 0, index: 0, error: 'regex inválida: x' })).toBe('regex inválida: x');
  });
});
