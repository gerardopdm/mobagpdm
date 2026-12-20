import type { Folder, ServerProfile } from "./types";

export function normId(id?: string) {
  return id ?? "";
}

export function childFolders(folders: Folder[], parentId: string): Folder[] {
  const pid = normId(parentId);
  return folders.filter((f) => normId(f.parentId) === pid);
}

/** Servidores en la carpeta y en todas sus subcarpetas. */
export function serverCountInFolderTree(folders: Folder[], servers: ServerProfile[], folderId: string): number {
  const ids = new Set<string>([folderId]);
  let grown = true;
  while (grown) {
    grown = false;
    for (const f of folders) {
      if (ids.has(normId(f.parentId)) && !ids.has(f.id)) {
        ids.add(f.id);
        grown = true;
      }
    }
  }
  return servers.filter((s) => ids.has(normId(s.folderId))).length;
}

/** No se puede mover `folderId` dentro de `targetParentId` si el destino es el mismo nodo o un descendiente. */
export function canMoveFolder(folders: Folder[], folderId: string, targetParentId: string): boolean {
  const target = normId(targetParentId);
  if (!folderId || folderId === target) return false;
  if (isDescendantOf(folders, folderId, target)) return false;
  return true;
}

export function isDescendantOf(folders: Folder[], ancestorId: string, maybeDescendantId: string): boolean {
  if (!ancestorId || !maybeDescendantId || ancestorId === maybeDescendantId) return false;
  let current = folders.find((f) => f.id === maybeDescendantId);
  while (current) {
    const pid = normId(current.parentId);
    if (!pid) return false;
    if (pid === ancestorId) return true;
    current = folders.find((f) => f.id === pid);
  }
  return false;
}

export function folderVisibleInFilter(
  folder: Folder,
  folders: Folder[],
  servers: ServerProfile[],
  q: string,
  serverMatches: (s: ServerProfile) => boolean,
): boolean {
  if (!q) return true;
  if (folder.name.toLowerCase().includes(q)) return true;
  if (servers.some((s) => normId(s.folderId) === folder.id && serverMatches(s))) return true;
  return childFolders(folders, folder.id).some((c) => folderVisibleInFilter(c, folders, servers, q, serverMatches));
}

export function folderOptionsTree(folders: Folder[]): { id: string; label: string }[] {
  const out: { id: string; label: string }[] = [];
  const walk = (parentId: string, depth: number) => {
    const kids = childFolders(folders, parentId).sort((a, b) => a.name.localeCompare(b.name, "es"));
    for (const f of kids) {
      const prefix = depth > 0 ? `${"—".repeat(depth)} ` : "";
      out.push({ id: f.id, label: `${prefix}${f.name}` });
      walk(f.id, depth + 1);
    }
  };
  walk("", 0);
  return out;
}