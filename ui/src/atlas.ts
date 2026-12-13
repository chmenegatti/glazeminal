// Cache LRU genérico. O renderer guarda um glifo rasterizado por chave
// (texto + estilo + cor); acima da capacidade despeja o menos usado.
export class LRU<T> {
  private map = new Map<string, T>();
  constructor(
    private capacity: number,
    private make: (key: string) => T,
  ) {}

  get(key: string): T {
    let v = this.map.get(key);
    if (v !== undefined) {
      this.map.delete(key); // move para o fim (mais recente)
      this.map.set(key, v);
      return v;
    }
    v = this.make(key);
    this.map.set(key, v);
    if (this.map.size > this.capacity) {
      const oldest = this.map.keys().next().value as string;
      this.map.delete(oldest);
    }
    return v;
  }

  has(key: string): boolean {
    return this.map.has(key);
  }

  clear(): void {
    this.map.clear();
  }

  get size(): number {
    return this.map.size;
  }
}
