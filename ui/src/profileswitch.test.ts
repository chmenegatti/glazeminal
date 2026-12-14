import { describe, expect, it } from 'vitest';
import { activeOf, moveSel, switchItems } from './profileswitch';

describe('switchItems', () => {
  it('lista sem perfil e perfis, com o ativo marcado', () => {
    const it = switchItems(['dia', 'Noite'], 'Noite', '');
    expect(it.map((i) => i.label)).toEqual(['Sem perfil', 'dia', 'Noite']);
    expect(it.map((i) => i.active)).toEqual([false, false, true]);
    expect(it[0]).toMatchObject({ kind: 'none', name: '' });
    expect(it[2]).toMatchObject({ kind: 'profile', name: 'Noite' });
  });
  it('sem perfil ativo marca Sem perfil', () => {
    expect(switchItems(['a'], '', '')[0].active).toBe(true);
  });
  it('filtra sem acento e sem maiúsculas', () => {
    expect(switchItems(['dia', 'Noite'], '', 'noi').map((i) => i.label)).toEqual(['Noite']);
    expect(switchItems(['ação'], '', 'ACAO').map((i) => i.label)).toEqual(['ação']);
    expect(switchItems(['dia'], '', 'sem').map((i) => i.label)).toEqual(['Sem perfil']);
  });
  it('sem perfis oferece criar', () => {
    const it = switchItems([], '', '');
    expect(it.map((i) => i.kind)).toEqual(['none', 'create']);
    expect(it[1].label).toBe('Criar perfil…');
    expect(switchItems([], '', 'x').map((i) => i.kind)).toEqual([]);
  });
});

describe('moveSel', () => {
  it('é circular', () => {
    expect(moveSel(0, -1, 3)).toBe(2);
    expect(moveSel(2, 1, 3)).toBe(0);
    expect(moveSel(1, 1, 3)).toBe(2);
    expect(moveSel(0, 1, 0)).toBe(0);
  });
});

describe('activeOf', () => {
  it('perfil sumido continua "ativo", para Sem perfil limpar', () => {
    expect(activeOf('', 'sumiu')).toBe('sumiu');
    expect(switchItems(['a'], activeOf('', 'sumiu'), '')[0].active).toBe(false);
    expect(activeOf('Noite', 'noite')).toBe('Noite');
    expect(activeOf('', '')).toBe('');
  });
});
