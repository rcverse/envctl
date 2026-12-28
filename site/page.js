(() => {
'use strict';
const root = document.documentElement, motion = root.classList.contains('motion');
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const between = (t, a, b) => Math.min(1, Math.max(0, (t - a) / (b - a)));

/* A scene is a function of time: render(t) shows exactly what belongs at that second, so pausing, replaying and jumping are all the same thing. Without motion, the page's own markup is the finished state. */
class Scene {
  constructor(home, parts, { dur, open = 0 }, progress) {
    const time = v => v === 'open' ? open : v === 'end' ? Infinity : v.startsWith('+') ? open + +v : +v, all = s => parts.flatMap(p => [...(p.matches(s) ? [p] : []), ...$$(s, p)]);
    Object.assign(this, { home, dur, progress, t: 0 });
    this.seam = $('.seam', home);
    this.shows = all('[data-at], [data-until]').map(el => [el, el.dataset.at ? time(el.dataset.at) : 0, el.dataset.until ? time(el.dataset.until) : Infinity]);
    this.flies = all('[data-fly]').map(el => [el, ...el.dataset.fly.split('|').map(s => $(s)), ...el.dataset.span.split(' ').map(time), +(el.dataset.fade || 0)]);
    this.rolls = all('.chat, #entry .in');
  }
  render(t) {
    this.t = t; let changed = false;
    for (const [el, a, b] of this.shows) { const yes = t >= a && t < b; if (el.classList.contains('on') !== yes) { el.classList.toggle('on', yes); changed = true; } }
    if (changed) this.rolls.forEach(r => { r.scrollTop = r.scrollHeight; });
    let near = 0, high = 0;
    for (const [el, from, to, a, b, fade] of this.flies) {
      const go = t >= a && t < b + fade; el.style.opacity = !go ? 0 : t < b ? 1 : 1 - between(t, b, b + fade); if (!go) continue;
      // It leaves from one resting place and settles exactly on the next, where its resting copy takes over or it fades away.
      if (to.matches('.win :is(.tag, .dots, .masked)')) el.style.fontSize = getComputedStyle(to).fontSize;
      // The two copies of a crossing tag keep one width, which goes from the first resting place's to the next's.
      const q = between(t, a, b), p = q ** 3 * (q * (6 * q - 15) + 10), wide = e => e.getBoundingClientRect().width;
      if (el.closest('.crossing')) el.firstElementChild.style.width = `${wide(from) + (wide(to) - wide(from)) * p}px`;
      el.style.setProperty('--lift', Math.sin(Math.PI * p));
      const base = el.offsetParent.getBoundingClientRect();
      const at = e => { const r = e.getBoundingClientRect(), box = e.matches('.landing'); return [r.left - base.left + (box ? (r.width - el.offsetWidth) / 2 : 0), r.top - base.top + (r.height - el.offsetHeight) / 2]; };
      const [x0, y0] = at(from), [x1, y1] = at(to), x = Math.max(4, Math.min(x0 + (x1 - x0) * p, base.width - el.offsetWidth - 4)), y = y0 + (y1 - y0) * p;
      el.style.transform = `translate(${x}px, ${y}px)`;
      const reach = el.offsetWidth / 2 + 30, off = Math.abs(x + el.offsetWidth / 2 - base.width / 2); if (off < reach) { near = 1 - off / reach; high = y + el.offsetHeight / 2; }
    }
    if (this.seam) { this.seam.style.top = `${high}px`; this.seam.style.transform = `translate(-50%, -50%) scaleY(${near})`; }
    if (this.progress) this.progress(t / this.dur);
  }
}
/* Plays one scene at a time in an area. It starts once enough of the area is in view, and waits while paused, off screen or in a hidden tab. */
class Player {
  constructor(area, controls) {
    Object.assign(this, { area, state: 'idle', held: false, seen: false }); this.controls = controls; [this.button, this.again] = $$('button', controls); controls.hidden = false;
    this.button.addEventListener('click', () => { this.held = !this.held; this.label(); this.run(); }); this.again.addEventListener('click', () => this.play());
    new IntersectionObserver(es => { const e = es.at(-1); this.seen = e.intersectionRect.height / Math.min(e.boundingClientRect.height, innerHeight) > .3; this.run(); }, { threshold: Array.from({ length: 21 }, (_, i) => i / 20) }).observe(area);
    document.addEventListener('visibilitychange', () => this.run());
  }
  label() { const now = this.state === 'done' ? 'done' : this.held ? 'play' : 'pause'; this.button.dataset.now = now; this.button.setAttribute('aria-label', now === 'play' ? 'Play' : 'Pause'); this.button.title = now === 'play' ? 'Play' : 'Pause'; this.again.title = 'Replay'; }
  set(scene) { this.scene = scene; scene.render(0); this.state = 'idle'; this.label(); }
  play(scene = this.scene) { this.scene = scene; this.held = false; this.state = 'playing'; scene.render(0); this.label(); this.run(); }
  from(t) { this.held = false; this.state = 'playing'; this.scene.render(t); this.label(); this.run(); }
  run() {
    if (this.state === 'idle' && this.seen) this.state = 'playing';
    if (this.ticking || this.state !== 'playing' || this.held || !this.seen || document.hidden) return;
    this.ticking = true; let last = performance.now();
    const tick = now => {
      if (this.state !== 'playing' || this.held || !this.seen || document.hidden) { this.ticking = false; return; }
      const t = Math.min(this.scene.dur, this.scene.t + Math.min(now - last, 100) / 1000); last = now; this.scene.render(t);
      if (t >= this.scene.dur) { this.state = 'done'; this.ticking = false; this.label(); } else requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }
}
const timing = el => ({ dur: +el.dataset.dur, open: +(el.dataset.open || 0) });

/* Tabs: click, or the arrow, Home and End keys */
function tabs(list) {
  const all = $$('[role="tab"]', list), choose = (tab, focus) => { all.forEach(b => { const yes = b === tab; b.setAttribute('aria-selected', yes); b.tabIndex = yes ? 0 : -1; $('#' + b.getAttribute('aria-controls')).classList.toggle('show', yes); }); if (focus) tab.focus(); };
  all.forEach((b, i) => { b.addEventListener('click', () => choose(b)); b.addEventListener('keydown', e => { const to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: all.length - 1 }[e.key]; if (to === undefined) return; e.preventDefault(); choose(all[(to + all.length) % all.length], true); }); });
  $('#' + all[0].getAttribute('aria-controls')).classList.add('show');
}
const demo = $('#demo'), run = $('#run');
tabs($('#collect .tabs'));
if (motion) {
  /* The opening is one story in four steps. A step's button goes to its first second, and its line fills as it plays. */
  const player = new Player(demo, $('.controls', demo)), steps = $$('.steps button', demo), from = steps.map(b => +b.dataset.from), { dur } = timing(demo);
  player.set(new Scene(demo, [demo], timing(demo), p => steps.forEach((b, i) => {
    const t = p * dur, end = from[i + 1] ?? dur; b.style.setProperty('--p', between(t, from[i], end));
    if (t >= from[i] && (t < end || i === steps.length - 1)) b.setAttribute('aria-current', 'step'); else b.removeAttribute('aria-current');
  })));
  steps.forEach((b, i) => b.addEventListener('click', () => player.from(from[i])));
  for (const s of [run, $('#move')]) new Player(s, $('.controls', s)).set(new Scene(s, [s], timing(s)));
  /* On a phone the two sides stack, and what crosses changes where the dark one starts. */
  const cut = new ResizeObserver(all => all.forEach(({ target: s }) => s.style.setProperty('--cut', `${$('h1 > .yours, h2 > .yours', s).getBoundingClientRect().top - s.getBoundingClientRect().top}px`)));
  cut.observe(demo); cut.observe(run);
}

/* Copy, with a selection to fall back on */
$$('[data-copy]').forEach(b => { const name = b.textContent; b.addEventListener('click', async () => { const pre = $('#' + b.dataset.copy); try { await navigator.clipboard.writeText(pre.textContent); b.textContent = 'Copied'; } catch { getSelection().selectAllChildren(pre); b.textContent = 'Selected'; } setTimeout(() => { b.textContent = name; }, 1600); }); });

const links = $$('.nav nav a'), places = links.map(a => $(a.getAttribute('href')));
const where = () => { let at = -1; places.forEach((p, i) => { if (p.getBoundingClientRect().top < innerHeight * .4) at = i; }); links.forEach((a, i) => { if (i === at) a.setAttribute('aria-current', 'true'); else a.removeAttribute('aria-current'); }); };
addEventListener('scroll', where, { passive: true }); where();
})();
