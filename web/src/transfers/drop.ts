export type Source = { file: File; path: string };

async function walk(entry: FileSystemEntry, prefix: string, files: Source[]) {
  const path = prefix + entry.name;
  if (entry.isFile) {
    const file = await new Promise<File>((resolve, reject) =>
      (entry as FileSystemFileEntry).file(resolve, reject),
    );
    files.push({ file, path });
    return;
  }
  const reader = (entry as FileSystemDirectoryEntry).createReader();
  for (;;) {
    const batch = await new Promise<FileSystemEntry[]>((resolve, reject) =>
      reader.readEntries(resolve, reject),
    );
    if (!batch.length) break;
    for (const child of batch) await walk(child, path + "/", files);
  }
}

export async function dropped(data: DataTransfer) {
  const entries = [...data.items]
    .filter((item) => item.kind === "file")
    .map((item) => item.webkitGetAsEntry?.() ?? item.getAsFile());
  const files: Source[] = [];
  for (const entry of entries.length ? entries : [...data.files]) {
    if (!entry) throw new Error("Cannot read this drop. Choose the files again.");
    if (entry instanceof File) files.push({ file: entry, path: entry.webkitRelativePath || entry.name });
    else await walk(entry, "", files);
  }
  if (!files.length) throw new Error("No files found. Choose a folder containing files.");
  return files;
}
