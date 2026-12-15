import { describe, expect, it } from 'vitest';
import { themeItems, themeNotice } from './themeswitch';

const th = (name: string) => ({ name, title: name, fg: 1, bg: 2, cursor: 1, selection: 2, ansi: [3, 4, 5, 6, 7, 8, 9, 10], user: false });
const all = ['dracula', 'nord', 'solarized-claro', 'solarized-escuro', 'tokyo-night'].map(th);

describe('themeItems', () => {
  it('mantém a ordem e marca o tema em vigor', () => {
    const it2 = themeItems(all, 'nord', '');
    expect(it2.map((i) => i.name)).toEqual(['dracula', 'nord', 'solarized-claro', 'solarized-escuro', 'tokyo-night']);
    expect(it2.filter((i) => i.active).map((i) => i.name)).toEqual(['nord']);
    expect(it2[1]).toMatchObject({ label: 'nord', fg: 1, bg: 2, ansi: [3, 4, 5, 6, 7, 8, 9, 10] });
  });

  it('filtra sem maiúsculas nem acento', () => {
    expect(themeItems(all, '', 'SOLAR').map((i) => i.name)).toEqual(['solarized-claro', 'solarized-escuro']);
    expect(themeItems([th('café')], '', 'cafe').map((i) => i.name)).toEqual(['café']);
  });
});

describe('themeNotice', () => {
  it('aviso de troca recusada no config.toml', () => {
    expect(themeNotice({ text: 'sem permissão' })).toBe('Tema não trocado: sem permissão');
  });
  it('diz o perfil quando a gravação era nele', () => {
    expect(themeNotice({ text: 'sem permissão', profile: 'noite' }))
      .toBe('Tema não trocado (perfil noite): sem permissão');
  });
});
