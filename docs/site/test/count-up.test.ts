import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { COUNT_UP_MS, createCountUp } from "../app/lib/count-up";

type Scope = { requestAnimationFrame?: unknown; cancelAnimationFrame?: unknown };
const scope = globalThis as Scope;
const real = { request: scope.requestAnimationFrame, cancel: scope.cancelAnimationFrame };

let queue = new Map<number, FrameRequestCallback>();
let next = 0;

beforeAll(() => {
  scope.requestAnimationFrame = (callback: FrameRequestCallback) => {
    next += 1;
    queue.set(next, callback);
    return next;
  };
  scope.cancelAnimationFrame = (id: number) => void queue.delete(id);
});

afterAll(() => {
  scope.requestAnimationFrame = real.request;
  scope.cancelAnimationFrame = real.cancel;
});

function frame(time: number) {
  const due = [...queue.values()];
  queue.clear();
  for (const callback of due) callback(time);
}

function watch(initial: number, reduced = false) {
  queue = new Map();
  const counter = createCountUp(initial, { reduced: () => reduced });
  const seen: number[] = [];
  const stop = counter.subscribe(() => seen.push(counter.get()));
  return { counter, seen, stop };
}

describe("the count-up", () => {
  test("starts at its first value and asks for no frame", () => {
    const { counter } = watch(745);
    expect(counter.get()).toBe(745);
    expect(queue.size).toBe(0);
  });

  test("eases through values between the old and the new one and lands exactly on the new one", () => {
    const { counter, seen } = watch(0);
    counter.to(100);
    expect(counter.get()).toBe(0);
    frame(1000);
    expect(counter.get()).toBe(0);
    frame(1000 + COUNT_UP_MS / 6);
    frame(1000 + COUNT_UP_MS / 2);
    expect(seen.length).toBe(2);
    expect(seen[0]!).toBeGreaterThan(0);
    expect(seen[0]!).toBeLessThan(seen[1]!);
    expect(seen[1]!).toBeLessThan(100);
    frame(1000 + COUNT_UP_MS);
    expect(counter.get()).toBe(100);
    expect(seen.at(-1)).toBe(100);
    expect(queue.size).toBe(0);
  });

  test("moves fast at first and slows into the end, the shape of an ease-out", () => {
    const { counter } = watch(0);
    counter.to(100);
    frame(0);
    frame(COUNT_UP_MS / 2);
    expect(counter.get()).toBeGreaterThan(50);
    frame(COUNT_UP_MS * 0.9);
    expect(100 - counter.get()).toBeLessThan(1);
  });

  test("counts down as well as up", () => {
    const { counter, seen } = watch(800);
    counter.to(200);
    frame(0);
    frame(200);
    frame(COUNT_UP_MS);
    expect(seen.every((value, i) => i === 0 || value < seen[i - 1]!)).toBe(true);
    expect(counter.get()).toBe(200);
  });

  test("jumps at once, with no frame, when the reader prefers reduced motion", () => {
    const { counter, seen } = watch(0, true);
    counter.to(100);
    expect(counter.get()).toBe(100);
    expect(seen).toEqual([100]);
    expect(queue.size).toBe(0);
  });

  test("starts a new target from where the last one had got to and drops the frame it had asked for", () => {
    const { counter } = watch(0);
    counter.to(100);
    frame(0);
    frame(COUNT_UP_MS / 2);
    const half = counter.get();
    expect(half).toBeGreaterThan(0);
    counter.to(0);
    expect(queue.size).toBe(1);
    frame(5000);
    frame(5000 + COUNT_UP_MS / 6);
    expect(counter.get()).toBeLessThan(half);
    frame(5000 + COUNT_UP_MS);
    expect(counter.get()).toBe(0);
  });

  test("does nothing for the value it already shows", () => {
    const { counter, seen } = watch(42);
    counter.to(42);
    expect(queue.size).toBe(0);
    expect(seen).toEqual([]);
  });

  test("stops telling a listener that unsubscribed", () => {
    const { counter, seen, stop } = watch(0);
    counter.to(100);
    frame(0);
    stop();
    frame(COUNT_UP_MS / 2);
    expect(seen).toEqual([]);
    expect(counter.get()).toBeGreaterThan(0);
  });

  test("takes its clock from the frame timestamp, so a late first frame does not skip the start", () => {
    const { counter } = watch(0);
    counter.to(100);
    frame(123456);
    expect(counter.get()).toBe(0);
    frame(123456 + COUNT_UP_MS / 2);
    expect(counter.get()).toBeGreaterThan(50);
  });

  test("can be stopped where it is", () => {
    const { counter } = watch(0);
    counter.to(100);
    frame(0);
    frame(100);
    const at = counter.get();
    counter.stop();
    expect(queue.size).toBe(0);
    expect(counter.get()).toBe(at);
  });
});
