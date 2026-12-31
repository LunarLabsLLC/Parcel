export function device(agent: string) {
  const browser = /Edg(iOS|A)?\//.test(agent)
    ? "Edge"
    : /Firefox\/|FxiOS\//.test(agent)
      ? "Firefox"
      : /Chrome\/|CriOS\//.test(agent)
        ? "Chrome"
        : /Version\/.+Safari\//.test(agent)
          ? "Safari"
          : undefined;
  const system = /iPad/.test(agent)
    ? "iPadOS"
    : /iPhone|iPod/.test(agent)
      ? "iOS"
      : /Android/.test(agent)
        ? "Android"
        : /Windows NT/.test(agent)
          ? "Windows"
          : /CrOS/.test(agent)
            ? "ChromeOS"
            : /Macintosh/.test(agent)
              ? "macOS"
              : /Linux/.test(agent)
                ? "Linux"
                : undefined;
  return { browser, system };
}

export function deviceName(agent: string, unknown = "An unknown browser") {
  const { browser, system } = device(agent);
  return browser && system ? browser + " on " + system : unknown;
}
