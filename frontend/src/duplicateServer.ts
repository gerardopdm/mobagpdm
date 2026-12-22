import type { ServerProfile } from "./types";

/** Nombre de copia al estilo MobaXterm: «Servidor (copia)», «Servidor (copia 2)», … */
export function duplicateServerName(sourceName: string, existingNames: string[]): string {
  const taken = new Set(existingNames.map((n) => n.toLowerCase()));
  const base = sourceName.trim() || "Sesión";
  const first = `${base} (copia)`;
  if (!taken.has(first.toLowerCase())) return first;
  for (let i = 2; i < 10_000; i++) {
    const candidate = `${base} (copia ${i})`;
    if (!taken.has(candidate.toLowerCase())) return candidate;
  }
  return `${base} (copia ${Date.now()})`;
}

export function serverProfileDuplicate(source: ServerProfile, existingNames: string[]): ServerProfile {
  return {
    ...source,
    id: "",
    name: duplicateServerName(source.name, existingNames),
    folderId: source.folderId ?? "",
    port: source.kind === "mqtt" ? source.port || 0 : source.port || 22,
  };
}