import type { WailsApp, WailsRuntime } from "../types";

export function getApp(): WailsApp | null {
  return window.go?.app?.App ?? window.go?.main?.App ?? null;
}

export function getRuntime(): WailsRuntime | null {
  return window.runtime ?? null;
}
