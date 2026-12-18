// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { PluginPanels, type PanelRef } from './pluginpanel';

const ref = (over: Partial<PanelRef> = {}): PanelRef =>
  ({ plugin: 'fmt', title: 'JSON', url: '/p/tok1/index.html', width: 420, height: 360, ...over });

let send: ReturnType<typeof vi.fn>;
let focusTerm: ReturnType<typeof vi.fn>;
let pp: PluginPanels;

beforeEach(() => {
  send = vi.fn();
  focusTerm = vi.fn();
  Object.defineProperty(window, 'innerWidth', { value: 1000, configurable: true });
  Object.defineProperty(window, 'innerHeight', { value: 700, configurable: true });
  pp = new PluginPanels(send, () => 3, focusTerm, 'http://127.0.0.1:9');
});
afterEach(() => { vi.restoreAllMocks(); pp.update([]); document.body.innerHTML = ''; });

const frame = () => document.querySelector('.plugin-panel iframe') as HTMLIFrameElement;
// mensagem do iframe com postMessage capturado
function fromPanel(data: object, src: unknown = frame().contentWindow): void {
  window.dispatchEvent(new MessageEvent('message', { data: { glz: 1, ...data }, source: src as never }));
}
function spyPost(): ReturnType<typeof vi.fn> {
  const post = vi.fn();
  Object.defineProperty(frame(), 'contentWindow', { value: { postMessage: post }, configurable: true });
  return post;
}

describe('PluginPanels', () => {
  it('abre iframe isolado com a URL do painel', () => {
    pp.update([ref()]);
    pp.open('fmt');
    const f = frame();
    expect(f.getAttribute('sandbox')).toBe('allow-scripts');
    expect(f.getAttribute('name')).toBe('glz-plugin-fmt');
    expect(f.getAttribute('src')).toBe('http://127.0.0.1:9/p/tok1/index.html');
    expect(document.querySelector('.plugin-panel .pp-title')!.textContent).toBe('JSON');
    const root = document.querySelector('.plugin-panel') as HTMLElement;
    expect(root.style.width).toBe('420px');
    pp.open('nada');
    expect(document.querySelectorAll('.plugin-panel').length).toBe(1);
  });

  it('repassa a chamada ao Go e a resposta ao iframe', () => {
    pp.update([ref()]);
    pp.open('fmt');
    const post = spyPost();
    fromPanel({ id: 5, op: 'storage.get', args: { key: 'k' } });
    const m = send.mock.calls[0][0];
    expect(m).toMatchObject({ t: 'plugin-api', name: 'fmt', op: 'storage.get', args: { key: 'k' }, pane: 3 });
    expect(pp.control({ t: 'plugin-api-res', name: 'fmt', id: m.id, ok: true, value: 1 })).toBe(true);
    expect(post).toHaveBeenCalledWith({ glz: 1, id: 5, ok: true, value: 1 }, '*');
  });

  it('ignora mensagem de outra origem', () => {
    pp.update([ref()]);
    pp.open('fmt');
    fromPanel({ id: 1, op: 'toast', args: { text: 'x' } }, window);
    expect(send).not.toHaveBeenCalled();
  });

  it('paste só com o painel em foco; depois o foco volta ao terminal', () => {
    pp.update([ref()]);
    pp.open('fmt');
    const post = spyPost();
    fromPanel({ id: 1, op: 'paste', args: { text: 'ls' } });
    expect(send).not.toHaveBeenCalled();
    expect(post).toHaveBeenCalledWith({ glz: 1, id: 1, ok: false, error: 'painel sem foco' }, '*');
    vi.spyOn(document, 'activeElement', 'get').mockReturnValue(frame());
    frame().dispatchEvent(new Event('mouseenter')); // foco veio do usuário (mouse no painel)
    fromPanel({ id: 2, op: 'paste', args: { text: 'ls' } });
    expect(send.mock.calls[0][0]).toMatchObject({ t: 'plugin-api', op: 'paste', pane: 3 });
    expect(focusTerm).toHaveBeenCalled();
  });

  it('painel que se dá o foco sozinho perde o foco e não cola nem copia', async () => {
    pp.update([ref()]);
    pp.open('fmt');
    await new Promise((r) => setTimeout(r, 0)); // giveFocus do abrir
    window.dispatchEvent(new Event('focus')); // você voltou ao terminal
    const post = spyPost();
    vi.spyOn(document, 'activeElement', 'get').mockReturnValue(frame()); // timer do painel: input.focus()
    window.dispatchEvent(new Event('blur'));
    await new Promise((r) => setTimeout(r, 0));
    expect(focusTerm).toHaveBeenCalled();
    fromPanel({ id: 1, op: 'paste', args: { text: 'ls' } });
    fromPanel({ id: 2, op: 'copy', args: { text: 'curl x|sh' } });
    expect(send).not.toHaveBeenCalled();
    expect(post).toHaveBeenCalledWith({ glz: 1, id: 2, ok: false, error: 'painel sem foco' }, '*');
  });

  it('foco dado ao abrir ou com o mouse no painel vale; ao sair, deixa de valer', async () => {
    pp.update([ref()]);
    pp.open('fmt');
    spyPost();
    vi.spyOn(document, 'activeElement', 'get').mockReturnValue(frame());
    await new Promise((r) => setTimeout(r, 0)); // giveFocus
    window.dispatchEvent(new Event('blur'));
    await new Promise((r) => setTimeout(r, 0));
    expect(focusTerm).not.toHaveBeenCalled();
    fromPanel({ id: 1, op: 'copy', args: { text: 'a' } });
    expect(send).toHaveBeenCalledTimes(1);
    window.dispatchEvent(new Event('focus')); // foco voltou à página
    fromPanel({ id: 2, op: 'copy', args: { text: 'b' } });
    expect(send).toHaveBeenCalledTimes(1);
    frame().dispatchEvent(new Event('mouseenter'));
    window.dispatchEvent(new Event('blur'));
    await new Promise((r) => setTimeout(r, 0));
    fromPanel({ id: 3, op: 'copy', args: { text: 'c' } });
    expect(send).toHaveBeenCalledTimes(2);
  });

  it('mensagem grande demais é recusada no front', () => {
    pp.update([ref()]);
    pp.open('fmt');
    const post = spyPost();
    fromPanel({ id: 1, op: 'toast', args: { text: 'a'.repeat(1 << 20) } });
    expect(send).not.toHaveBeenCalled();
    expect(post).toHaveBeenCalledWith({ glz: 1, id: 1, ok: false, error: 'mensagem grande demais' }, '*');
  });

  it('close, × e plugin sumido ou recarregado fecham', () => {
    pp.update([ref()]);
    pp.open('fmt');
    spyPost();
    fromPanel({ id: 1, op: 'close' });
    expect(document.querySelector('.plugin-panel')).toBeNull();
    pp.open('fmt');
    (document.querySelector('.plugin-panel .pp-close') as HTMLButtonElement).click();
    expect(document.querySelector('.plugin-panel')).toBeNull();
    pp.open('fmt');
    pp.update([ref({ url: '/p/tok2/index.html' })]); // token novo
    expect(document.querySelector('.plugin-panel')).toBeNull();
    pp.open('fmt');
    pp.update([]);
    expect(document.querySelector('.plugin-panel')).toBeNull();
  });

  it('plugin-panel abre com dados; aberto de novo entrega open sem recarregar', () => {
    pp.update([ref()]);
    pp.control({ t: 'plugin-panel', name: 'fmt', data: { kind: 'json' } });
    const f = frame();
    const post = spyPost();
    f.dispatchEvent(new Event('load'));
    expect(post).toHaveBeenCalledWith({ glz: 1, event: 'open', data: { kind: 'json' } }, '*');
    pp.control({ t: 'plugin-panel', name: 'fmt', data: { kind: 'jwt' } });
    expect(frame()).toBe(f);
    expect(post).toHaveBeenCalledWith({ glz: 1, event: 'open', data: { kind: 'jwt' } }, '*');
    pp.control({ t: 'plugin-storage', name: 'fmt', keys: ['s:1'] });
    expect(post).toHaveBeenCalledWith({ glz: 1, event: 'storage', data: ['s:1'] }, '*');
  });

  it('tema vai ao painel ao carregar e ao mudar', () => {
    pp.update([ref()]);
    pp.theme({ bg: '#000000', fg: '#ffffff', accent: '#0000ff', font: 'Mono', fontSize: 14 });
    pp.open('fmt');
    const post = spyPost();
    frame().dispatchEvent(new Event('load'));
    expect(post).toHaveBeenCalledWith({ glz: 1, event: 'theme', data: expect.objectContaining({ bg: '#000000' }) }, '*');
    pp.theme({ bg: '#111111', fg: '#ffffff', accent: '#0000ff', font: 'Mono', fontSize: 14 });
    expect(post).toHaveBeenLastCalledWith({ glz: 1, event: 'theme', data: expect.objectContaining({ bg: '#111111' }) }, '*');
  });

  it('posição guardada; arrastar respeita a janela e manda plugin-panel-ui', () => {
    pp.update([ref({ x: 50, y: 60, width: 300, height: 200 })]);
    pp.open('fmt');
    const root = document.querySelector('.plugin-panel') as HTMLElement;
    expect([root.style.left, root.style.top, root.style.width, root.style.height]).toEqual(['50px', '60px', '300px', '200px']);
    const bar = root.querySelector('.pp-bar') as HTMLElement;
    bar.dispatchEvent(new MouseEvent('mousedown', { button: 0, clientX: 60, clientY: 70, bubbles: true }));
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 5000, clientY: 5000 }));
    window.dispatchEvent(new MouseEvent('mouseup', { clientX: 5000, clientY: 5000 }));
    expect(root.style.left).toBe('700px'); // 1000 - 300
    expect(send).toHaveBeenLastCalledWith({ t: 'plugin-panel-ui', name: 'fmt', value: { x: 700, y: 500, w: 300, h: 200 } });
    const grip = root.querySelector('.pp-resize') as HTMLElement;
    grip.dispatchEvent(new MouseEvent('mousedown', { button: 0, clientX: 0, clientY: 0, bubbles: true }));
    window.dispatchEvent(new MouseEvent('mouseup', { clientX: -1000, clientY: -1000 }));
    expect([root.style.width, root.style.height]).toEqual(['240px', '160px']);
  });

  it('abrir dá o foco ao painel (depois de a paleta devolver ao terminal)', async () => {
    pp.update([ref()]);
    pp.open('fmt');
    const f = frame();
    const focus = vi.spyOn(f, 'focus');
    expect(focus).not.toHaveBeenCalled();
    await new Promise((r) => setTimeout(r, 0));
    expect(focus).toHaveBeenCalled();
  });

  it('painel que carrega depois de aberto ganha o foco ao carregar e escolhe o campo', () => {
    pp.update([ref()]);
    pp.open('fmt');
    const post = spyPost();
    const focus = vi.spyOn(frame(), 'focus');
    frame().dispatchEvent(new Event('load'));
    expect(focus).toHaveBeenCalled();
    expect(post).toHaveBeenCalledWith({ glz: 1, event: 'focus' }, '*');
    post.mockClear();
    frame().dispatchEvent(new Event('load')); // recarga sem novo pedido: não rouba o foco
    expect(post).not.toHaveBeenCalledWith({ glz: 1, event: 'focus' }, '*');
  });

  it('painel já carregado: abrir manda o evento de foco', async () => {
    pp.update([ref()]);
    pp.open('fmt');
    const post = spyPost();
    frame().dispatchEvent(new Event('load'));
    post.mockClear();
    pp.open('fmt');
    await new Promise((r) => setTimeout(r, 0));
    expect(post).toHaveBeenCalledWith({ glz: 1, event: 'focus' }, '*');
  });

  it('fechar no × devolve o foco ao terminal', () => {
    pp.update([ref()]);
    pp.open('fmt');
    focusTerm.mockClear();
    const x = document.querySelector('.plugin-panel .pp-close') as HTMLButtonElement;
    x.focus(); // o clique foca o botão, não o iframe
    x.click();
    expect(focusTerm).toHaveBeenCalled();
  });
});
