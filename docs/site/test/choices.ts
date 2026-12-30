/** Gives a native control a value the way a reader does, so that React hears it. */
export function give(control: HTMLInputElement | HTMLSelectElement, value: string) {
  Object.getOwnPropertyDescriptor(Object.getPrototypeOf(control), "value")!.set!.call(control, value);
  control.dispatchEvent(new window.Event("input", { bubbles: true }) as unknown as Event);
  control.dispatchEvent(new window.Event("change", { bubbles: true }) as unknown as Event);
}

/** The words of every choice of one list or one row of segments. */
export function choicesOf(group: Element | null): string[] {
  const list = group?.querySelector("select");
  if (list) return [...list.options].map((option) => option.text);
  return [...(group?.querySelectorAll(".k-segment") ?? [])].map((segment) => segment.textContent!);
}

/** Takes the choice with these words, from a list or from a row of segments. */
export function take(group: Element, words: string) {
  const list = group.querySelector("select");
  if (list) return give(list, [...list.options].find((option) => option.text === words)!.value);
  [...group.querySelectorAll<HTMLElement>(".k-segment")].find((segment) => segment.textContent === words)!.click();
}
