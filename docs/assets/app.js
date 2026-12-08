/* Mio docs — interactions */
(function () {
  'use strict';

  var root = document.documentElement;
  var body = document.body;

  /* ---------- theme ---------- */
  var THEME_KEY = 'mio-docs-theme';
  function applyTheme(theme) {
    root.setAttribute('data-theme', theme);
    var meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', theme === 'dark' ? '#0d1117' : '#ffffff');
    document.querySelectorAll('[data-theme-icon]').forEach(function (el) {
      el.style.display = el.getAttribute('data-theme-icon') === theme ? '' : 'none';
    });
  }
  var stored = null;
  try { stored = localStorage.getItem(THEME_KEY); } catch (e) {}
  var prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
  applyTheme(stored || (prefersDark ? 'dark' : 'light'));

  var themeBtn = document.getElementById('themeBtn');
  if (themeBtn) {
    themeBtn.addEventListener('click', function () {
      var next = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      applyTheme(next);
      try { localStorage.setItem(THEME_KEY, next); } catch (e) {}
    });
  }

  /* ---------- mobile nav ---------- */
  var menuBtn = document.getElementById('menuBtn');
  var scrim = document.querySelector('.scrim');
  function closeNav() { body.classList.remove('nav-open'); if (menuBtn) menuBtn.setAttribute('aria-expanded', 'false'); }
  if (menuBtn) {
    menuBtn.addEventListener('click', function () {
      var open = body.classList.toggle('nav-open');
      menuBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
    });
  }
  if (scrim) scrim.addEventListener('click', closeNav);
  document.querySelectorAll('.sidebar a').forEach(function (a) {
    a.addEventListener('click', closeNav);
  });

  /* ---------- syntax highlighting ---------- */
  var GO_KEYWORDS = ('break case chan const continue default defer else fallthrough for func go goto if ' +
    'import interface map package range return select struct switch type var nil true false iota').split(' ');

  function esc(s) {
    return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }
  function span(cls, text) { return '<span class="' + cls + '">' + esc(text) + '</span>'; }

  function highlightGo(src) {
    var out = '', last = 0, m;
    var re = /(\/\/[^\n]*|\/\*[\s\S]*?\*\/)|(`[^`]*`|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|\b(0x[0-9a-fA-F]+|\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)\b|([A-Za-z_]\w*)/g;
    while ((m = re.exec(src)) !== null) {
      out += esc(src.slice(last, m.index));
      if (m[1]) out += span('tok-com', m[1]);
      else if (m[2]) out += span('tok-str', m[2]);
      else if (m[3]) out += span('tok-num', m[3]);
      else if (m[4]) {
        var word = m[4];
        var after = src.charAt(m.index + word.length);
        if (GO_KEYWORDS.indexOf(word) >= 0) out += span('tok-key', word);
        else if (after === '(') out += span('tok-fn', word);
        else if (/^[A-Z][a-zA-Z0-9_]*$/.test(word)) out += span('tok-fn', word);
        else out += esc(word);
      }
      last = m.index + m[0].length;
    }
    return out + esc(src.slice(last));
  }

  function highlightJSON(src) {
    var out = '', last = 0, m;
    var re = /("(?:\\.|[^"\\])*")(\s*:)?|\b(true|false|null)\b|(-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)/g;
    while ((m = re.exec(src)) !== null) {
      out += esc(src.slice(last, m.index));
      if (m[1]) {
        out += m[2] ? span('tok-key', m[1]) + esc(m[2]) : span('tok-str', m[1]);
      } else if (m[3]) out += span('tok-key', m[3]);
      else if (m[4]) out += span('tok-num', m[4]);
      last = m.index + m[0].length;
    }
    return out + esc(src.slice(last));
  }

  function highlightBash(src) {
    var out = '', last = 0, m;
    var re = /(#[^\n]*)|("(?:\\.|[^"\\])*"|'[^']*')|(^|\n)(\$\s)/g;
    while ((m = re.exec(src)) !== null) {
      out += esc(src.slice(last, m.index));
      if (m[1]) out += span('tok-com', m[1]);
      else if (m[2]) out += span('tok-str', m[2]);
      else out += esc(m[3] || '') + span('tok-com', m[4]);
      last = m.index + m[0].length;
    }
    return out + esc(src.slice(last));
  }

  document.querySelectorAll('pre > code').forEach(function (code) {
    var lang = code.getAttribute('data-lang') || '';
    var src = code.textContent;
    if (lang === 'go') code.innerHTML = highlightGo(src);
    else if (lang === 'json') code.innerHTML = highlightJSON(src);
    else if (lang === 'sh' || lang === 'bash') code.innerHTML = highlightBash(src);
  });

  /* ---------- copy buttons ---------- */
  document.querySelectorAll('pre').forEach(function (pre) {
    var btn = document.createElement('button');
    btn.className = 'copy-btn';
    btn.type = 'button';
    btn.textContent = '복사';
    btn.setAttribute('aria-label', '코드 복사');
    btn.addEventListener('click', function () {
      var code = pre.querySelector('code');
      var text = code ? code.textContent : pre.textContent;
      function done() {
        btn.textContent = '복사됨';
        btn.classList.add('done');
        setTimeout(function () { btn.textContent = '복사'; btn.classList.remove('done'); }, 1600);
      }
      if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(text).then(done, fallback);
      } else { fallback(); }
      function fallback() {
        var ta = document.createElement('textarea');
        ta.value = text;
        ta.setAttribute('readonly', '');
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        try { document.execCommand('copy'); done(); } catch (e) { btn.textContent = '실패'; }
        document.body.removeChild(ta);
      }
    });
    pre.appendChild(btn);
  });

  /* ---------- build "on this page" toc + scrollspy ---------- */
  var headings = Array.prototype.slice.call(document.querySelectorAll('.content h2[id], .content h3[id]'));
  var toc = document.getElementById('tocNav');
  if (toc) {
    headings.forEach(function (h) {
      var a = document.createElement('a');
      a.href = '#' + h.id;
      a.textContent = h.textContent.replace(/\s*#\s*$/, '');
      if (h.tagName === 'H3') a.className = 'lvl3';
      toc.appendChild(a);
    });
  }

  var linkMap = {};
  document.querySelectorAll('.sidebar .nav a[href^="#"]').forEach(function (a) {
    linkMap[a.getAttribute('href').slice(1)] = a;
  });
  var tocLinks = {};
  document.querySelectorAll('#tocNav a').forEach(function (a) {
    tocLinks[a.getAttribute('href').slice(1)] = a;
  });

  var currentId = null;
  function setActive(id) {
    if (!id || id === currentId) return;
    currentId = id;
    document.querySelectorAll('.nav a.active, .toc a.active').forEach(function (a) { a.classList.remove('active'); });
    if (linkMap[id]) linkMap[id].classList.add('active');
    if (tocLinks[id]) tocLinks[id].classList.add('active');
  }

  var visible = new Map();
  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (e) {
        if (e.isIntersecting) visible.set(e.target.id, e.boundingClientRect.top);
        else visible.delete(e.target.id);
      });
      if (visible.size) {
        var best = null, bestTop = Infinity;
        visible.forEach(function (top, id) {
          if (top < bestTop) { bestTop = top; best = id; }
        });
        if (best) setActive(best);
      }
    }, { rootMargin: '-70px 0px -70% 0px', threshold: 0 });
    headings.forEach(function (h) { io.observe(h); });
  }
  if (location.hash) setActive(location.hash.slice(1));
  else if (headings.length) setActive(headings[0].id);

  /* ---------- search ---------- */
  var searchInput = document.getElementById('search');
  var searchStatus = document.getElementById('searchStatus');
  var sections = Array.prototype.slice.call(document.querySelectorAll('.content section[data-search]'));
  var navLinks = Array.prototype.slice.call(document.querySelectorAll('.sidebar .nav a'));
  var navGroups = Array.prototype.slice.call(document.querySelectorAll('.sidebar .nav-group'));
  var navEmpty = document.getElementById('navEmpty');
  var hero = document.querySelector('.hero');

  sections.forEach(function (sec) {
    sec._haystack = (sec.textContent + ' ' + (sec.getAttribute('data-keywords') || '')).toLowerCase();
  });
  var linkHay = {};
  navLinks.forEach(function (a) { linkHay[a.getAttribute('href')] = (a.textContent + ' ' + (a.getAttribute('data-keywords') || '')).toLowerCase(); });
  navGroups.forEach(function (g) {
    var id = g.getAttribute('data-group');
    g._haystack = id ? (id + ' ').toLowerCase() : '';
  });

  function runSearch(q) {
    q = q.trim().toLowerCase();
    body.classList.toggle('searching', !!q);
    if (!q) {
      sections.forEach(function (s) { s.style.display = ''; });
      navLinks.forEach(function (a) { a.classList.remove('hidden'); });
      navGroups.forEach(function (g) { g.classList.remove('hidden'); });
      if (hero) hero.style.display = '';
      if (navEmpty) navEmpty.classList.remove('show');
      if (searchStatus) { searchStatus.classList.remove('show'); searchStatus.textContent = ''; }
      return;
    }
    var hits = 0;
    sections.forEach(function (s) {
      var hit = s._haystack.indexOf(q) >= 0;
      s.style.display = hit ? '' : 'none';
      if (hit) hits++;
    });
    navLinks.forEach(function (a) {
      var href = a.getAttribute('href');
      var hit = (linkHay[href] || '').indexOf(q) >= 0 || (a.getAttribute('data-keywords') || '').toLowerCase().indexOf(q) >= 0;
      a.classList.toggle('hidden', !hit);
    });
    navGroups.forEach(function (g) {
      var any = g.querySelectorAll('.nav a:not(.hidden)').length > 0 || (g._haystack || '').indexOf(q) >= 0;
      g.classList.toggle('hidden', !any);
    });
    if (hero) hero.style.display = 'none';
    if (navEmpty) navEmpty.classList.toggle('show', hits === 0);
    if (searchStatus) {
      searchStatus.classList.add('show');
      searchStatus.textContent = hits ? '검색 결과 ' + hits + '개 섹션' : '일치하는 항목이 없습니다.';
    }
  }

  if (searchInput) {
    var t = null;
    searchInput.addEventListener('input', function () {
      clearTimeout(t);
      var v = searchInput.value;
      t = setTimeout(function () { runSearch(v); }, 90);
    });
    searchInput.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') { searchInput.value = ''; runSearch(''); searchInput.blur(); }
      if (e.key === 'Enter') {
        var first = document.querySelector('.content section[data-search]:not([style*="none"])');
        if (first) { first.scrollIntoView({ block: 'start' }); }
      }
    });
    document.addEventListener('keydown', function (e) {
      var tag = (e.target && e.target.tagName) || '';
      if ((e.key === '/' || ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k')) && tag !== 'INPUT' && tag !== 'TEXTAREA') {
        e.preventDefault();
        searchInput.focus();
        searchInput.select();
      }
    });
  }

  /* ---------- hint for section anchors ---------- */
  document.querySelectorAll('.content h2[id], .content h3[id]').forEach(function (h) {
    var a = document.createElement('a');
    a.className = 'anchor';
    a.href = '#' + h.id;
    a.setAttribute('aria-label', '이 섹션 링크');
    a.textContent = '#';
    h.appendChild(a);
  });

  /* ---------- back to top ---------- */
  var toTop = document.querySelector('.to-top');
  if (toTop) {
    window.addEventListener('scroll', function () {
      toTop.classList.toggle('show', window.scrollY > 600);
    }, { passive: true });
    toTop.addEventListener('click', function () {
      window.scrollTo({ top: 0, behavior: 'smooth' });
    });
  }
})();
