// Not inline in index.html: the CSP forbids inline scripts (docs/decisions/0004-frontend.md).
(function () {
  try {
    if (localStorage.getItem('app:theme') === 'dark') {
      document.documentElement.setAttribute('data-theme', 'dark');
    }
  } catch (e) {
  }
})();
