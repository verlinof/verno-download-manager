export function getApp() {
  return window.go?.app?.App || window.go?.main?.App || null;
}

export function getRuntime() {
  return window.runtime || null;
}
