try {
  const platform = navigator.userAgentData?.platform || navigator.platform || navigator.userAgent;
  const flags = document.documentElement.dataset;
  flags.platform = /mac|iphone|ipad/i.test(platform) ? 'mac' : 'other';
  if (location.search.length > 1) flags.query = '';
} catch {}
