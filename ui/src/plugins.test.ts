// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PluginConsent, permText, newErrors } from './plugins';

describe('permText', () => {
  it('diz o que o plugin pede', () => {
    expect(permText(['pane.read'])).toBe('Pede: ler o texto da tela e a seleção.');
    expect(permText([])).toBe('Não pede nada além do que recebe.');
    expect(permText(['ui.panel', 'storage', 'pane.write'])).toBe(
      'Pede: mostrar uma janela própria, guardar dados próprios, escrever no terminal (colar comandos).');
  });

  it('escrever no terminal fica em destaque na caixa', () => {
    new PluginConsent(() => {}).update([{ name: 'snippets', version: '1', sha: 's', perms: ['pane.read', 'pane.write'] }]);
    const d = document.querySelectorAll('.plugin-consent .pc-perms .danger');
    expect([...d].map((e) => e.textContent)).toEqual(['escrever no terminal (colar comandos)']);
    document.body.innerHTML = '';
  });
});

describe('newErrors', () => {
  it('só os erros que ainda não foram mostrados', () => {
    expect(newErrors(['a: x'], ['a: x', 'b: y'])).toEqual(['b: y']);
  });
});

describe('PluginConsent', () => {
  afterEach(() => { document.body.innerHTML = ''; });
  const links = { name: 'links', version: '0.1.0', sha: 'abc', perms: ['pane.read'] };

  it('mostra o primeiro pendente e manda Permitir com o sha', () => {
    const send = vi.fn();
    const c = new PluginConsent(send);
    c.update([links, { name: 'fmt', version: '1', sha: 'd', perms: [] }]);
    const box = document.querySelector('.plugin-consent')!;
    expect(box.textContent).toContain('Plugin links 0.1.0 quer rodar');
    expect(box.textContent).toContain('ler o texto da tela e a seleção');
    (box.querySelector('button.allow') as HTMLButtonElement).click();
    expect(send).toHaveBeenCalledWith({ t: 'plugin-allow', name: 'links', text: 'abc' });
  });

  it('Agora não manda plugin-deny; some quando não há mais pendente', () => {
    const send = vi.fn();
    const c = new PluginConsent(send);
    c.update([links]);
    (document.querySelector('.plugin-consent button.deny') as HTMLButtonElement).click();
    expect(send).toHaveBeenCalledWith({ t: 'plugin-deny', name: 'links' });
    c.update([]);
    expect(document.querySelector('.plugin-consent')).toBeNull();
  });
});
