let part: Promise<typeof import('./hat')> | undefined;

/** A `ref` for the one with the hat: its brim is fetched the first time the visitor leaves the tab, and grows each time they come back. */
export function wearsHat(runner: HTMLElement | null) {
  if (!runner) return undefined;
  let hat: Promise<{ grow: () => void; off: () => void } | undefined> | undefined;
  let here = true;
  const wear = () => {
    part ??= import('./hat');
    hat ??= part.then(
      ({ wearHat }) => (here ? wearHat(runner) : undefined),
      () => void (part = hat = undefined),
    );
  };
  const turn = () => {
    if (document.visibilityState === 'hidden') wear();
    else void hat?.then((worn) => worn?.grow());
  };
  if (part) wear();
  document.addEventListener('visibilitychange', turn);
  return () => {
    here = false;
    document.removeEventListener('visibilitychange', turn);
    void hat?.then((worn) => worn?.off());
  };
}
