(function () {
  try {
    if (localStorage.getItem('app:theme') === 'dark') {
      document.documentElement.setAttribute('data-theme', 'dark');
    }
  } catch (e) {
  }
})();
