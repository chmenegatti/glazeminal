// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from 'vitest';
import { AboutOverlay, statusText, toastText, wantsToast } from './about';

const buttons = () => [...document.querySelectorAll('button')];
const byText = (t: string) => buttons().find((b) => b.textContent === t)!;

afterEach(() => { document.body.innerHTML = ''; });

describe('statusText', () => {
  it('cada estado', () => {
    expect(statusText({ state: 'checking' }, '0.1.0')).toBe('Verificando…');
    expect(statusText({ state: 'latest' }, '0.1.0')).toBe('Você está na versão mais recente.');
    expect(statusText({ state: 'available', version: '0.2.0' }, '0.1.0')).toBe('Versão 0.2.0 disponível');
    expect(statusText({ state: 'error', error: 'Não foi possível verificar agora.' }, '0.1.0')).toBe('Não foi possível verificar agora.');
    expect(statusText({ state: 'dev' }, '')).toBe('Versão de desenvolvimento: sem verificação.');
  });
  it('sem resultado: vazio, ou dev sem versão', () => {
    expect(statusText(undefined, '0.1.0')).toBe('');
    expect(statusText(undefined, '')).toBe('Versão de desenvolvimento: sem verificação.');
  });
});

it('toastText', () => {
  expect(toastText({ state: 'available', version: '0.2.0' })).toBe('Glazeminal 0.2.0 disponível — veja em Sobre (menu ☰)');
});

describe('AboutOverlay', () => {
  it('botão envia update-check e desabilita em checking', () => {
    const sent: object[] = [];
    const o = new AboutOverlay('0.1.0', undefined, (m) => sent.push(m), () => {});
    const btn = byText('Verificar atualizações');
    btn.click();
    expect(sent).toEqual([{ t: 'update-check' }]);
    o.setUpdate({ state: 'checking' });
    expect(btn.disabled).toBe(true);
    expect(document.body.textContent).toContain('Verificando…');
    o.setUpdate({ state: 'error', error: 'Não foi possível verificar agora.' });
    expect(btn.disabled).toBe(false);
    expect(document.body.textContent).toContain('Não foi possível verificar agora.');
    o.destroy();
  });

  it('available mostra notas e Ver release abre a url', () => {
    const sent: object[] = [];
    const o = new AboutOverlay('0.1.0', { state: 'available', version: '0.2.0', url: 'https://x/r', notes: 'novidades' }, (m) => sent.push(m), () => {});
    expect(document.body.textContent).toContain('Versão 0.2.0 disponível');
    expect(document.body.textContent).toContain('novidades');
    byText('Ver release').click();
    expect(sent).toContainEqual({ t: 'open', text: 'https://x/r', kind: 'url' });
    o.setUpdate({ state: 'latest' });
    expect(buttons().some((b) => b.textContent === 'Ver release')).toBe(false);
    expect(document.body.textContent).not.toContain('novidades');
    o.destroy();
  });

  it('mostra versão, autor e links que abrem no navegador', () => {
    const sent: object[] = [];
    const o = new AboutOverlay('0.1.0-rc.1', undefined, (m) => sent.push(m), () => {});
    const t = document.body.textContent!;
    expect(t).toContain('0.1.0-rc.1');
    expect(t).toContain('Cesar Menegatti');
    expect(t).toContain('github.com/chmenegatti/glazeminal');
    const issues = [...document.querySelectorAll('a')].find((a) => a.textContent?.endsWith('/issues'))!;
    issues.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
    expect(sent).toContainEqual({ t: 'open', text: 'https://github.com/chmenegatti/glazeminal/issues', kind: 'url' });
    o.destroy();
  });

  it('clique fora fecha; destroy tira da tela', () => {
    let closed = 0;
    const o = new AboutOverlay('0.1.0', undefined, () => {}, () => closed++);
    const ov = document.querySelector('.help-overlay')!;
    ov.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
    expect(closed).toBe(1);
    o.destroy();
    expect(document.querySelector('.help-overlay')).toBeNull();
  });
});

describe('wantsToast', () => {
  const a = { state: 'available', version: '0.2.0', toast: true } as const;
  it('só available da automática', () => {
    expect(wantsToast(a, false)).toBe(true);
    expect(wantsToast({ ...a, toast: false }, false)).toBe(false);
    expect(wantsToast({ state: 'latest', toast: true }, false)).toBe(false);
  });
  it('não cobre um aviso da config na tela (o menu ☰ já avisa)', () => {
    expect(wantsToast(a, true)).toBe(false);
  });
});
