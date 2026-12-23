// The links created in this browser. There are no accounts, so this list lives
// in localStorage and nowhere else.
export interface SavedLink {
  short: string;
  shortUrl: string;
  url: string;
  expiresAt: string;
  clicks: number;
}

const KEY = "shortcut.links";
const MAX_LINKS = 20;

export function loadLinks(): SavedLink[] {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(KEY) ?? "[]");
    return Array.isArray(saved) ? saved : [];
  } catch {
    return [];
  }
}

export function saveLinks(links: SavedLink[]): void {
  try {
    localStorage.setItem(KEY, JSON.stringify(links));
  } catch {
    // Storage is full or blocked: the list still works until the page closes.
  }
}

export function addLink(links: SavedLink[], link: SavedLink): SavedLink[] {
  return [link, ...links.filter((other) => other.short !== link.short)].slice(0, MAX_LINKS);
}
