(() => {
'use strict';
const root = document.documentElement, motion = root.classList.contains('motion');
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const between = (t, a, b) => Math.min(1, Math.max(0, (t - a) / (b - a)));
const smooth = p => p * p * (3 - 2 * p);

/* A scene is a function of time: render(t) shows exactly what belongs at that second, so pausing, replaying and jumping are all the same thing. Without motion, the page's own markup is the finished state. */
class Scene {
  constructor(home, parts, { dur, open = 0 }, progress) {
    const time = v => v === 'open' ? open : v.startsWith('+') ? open + +v : +v, all = s => parts.flatMap(p => [...(p.matches(s) ? [p] : []), ...$$(s, p)]);
    Object.assign(this, { home, dur, progress, t: 0 });
    this.shows = all('[data-at], [data-until]').map(el => [el, el.dataset.at ? time(el.dataset.at) : 0, el.dataset.until ? time(el.dataset.until) : Infinity]);
    this.types = all('[data-type]').map(el => [letters(el), ...el.dataset.type.split(' ').map(time)]);
    this.flies = all('[data-fly]').map(el => [el, ...el.dataset.fly.split('|').map(s => $(s)), ...el.dataset.span.split(' ').map(time)]);
    this.steps = all('[data-step]').map(el => [el, ...el.dataset.step.split(' ').map(time)]);
    this.rolls = all('.chat, .shell, .entry .in');
  }
  render(t) {
    this.t = t; let changed = false;
    for (const [el, a, b] of this.shows) { const yes = t >= a && t < b; if (el.classList.contains('on') !== yes) { el.classList.toggle('on', yes); changed = true; } }
    for (const [chars, a, b] of this.types) { const n = Math.round(chars.length * between(t, a, b)); chars.forEach((c, i) => c.classList.toggle('on', i < n)); }
    for (const [el, a, b] of this.steps) el.style.setProperty('--p', between(t, a, b));
    if (changed) this.rolls.forEach(r => { r.scrollTop = r.scrollHeight; });
    for (const [el, from, to, a, b] of this.flies) {
      const go = t >= a && t < b; el.style.opacity = go ? Math.min(between(t, a, a + .15), 1 - between(t, b - .1, b)) : 0; if (!go) continue;
      const base = el.offsetParent.getBoundingClientRect(), p = smooth(between(t, a + .15, b - .1)), at = e => { let r = e.getBoundingClientRect(); if (!r.width && e.previousElementSibling) r = e.previousElementSibling.getBoundingClientRect(); return [r.left - base.left + (e.matches('.slot-in') ? (r.width - el.offsetWidth) / 2 : 0), r.top - base.top + r.height / 2 - el.offsetHeight / 2]; };
      const [x0, y0] = at(from), [x1, y1] = at(to), keep = x => Math.max(6, Math.min(x, base.width - el.offsetWidth - 6));
      el.style.transform = `translate(${keep(x0 + (x1 - x0) * p)}px, ${y0 + (y1 - y0) * p - Math.sin(Math.PI * p) * 22}px)`;
    }
    if (this.progress) this.progress(t / this.dur);
  }
}
/* Letters are shown one at a time in the room the whole text needs, so nothing moves as it is typed. */
const split = new Map();
function letters(el) {
  if (split.has(el)) return split.get(el);
  const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT), nodes = []; while (walk.nextNode()) nodes.push(walk.currentNode);
  const chars = nodes.flatMap(n => { const spans = [...n.data].map(c => Object.assign(document.createElement('span'), { className: 'ch', textContent: c })); n.replaceWith(...spans); return spans; });
  split.set(el, chars); return chars;
}
/* Plays one scene at a time in an area. It starts once enough of the area is in view, and waits while paused, off screen or in a hidden tab. */
class Player {
  constructor(area, controls) {
    Object.assign(this, { area, state: 'idle', held: false, seen: false }); this.controls = controls; [this.button, this.again] = $$('button', controls); controls.hidden = false;
    this.button.addEventListener('click', () => { this.held = !this.held; this.label(); this.run(); }); this.again.addEventListener('click', () => this.play());
    new IntersectionObserver(es => { const e = es.at(-1); this.seen = e.intersectionRect.height / Math.min(e.boundingClientRect.height, innerHeight) > .25; this.run(); }, { threshold: Array.from({ length: 21 }, (_, i) => i / 20) }).observe(area);
    document.addEventListener('visibilitychange', () => this.run());
  }
  label() { const now = this.state === 'done' ? 'done' : this.held ? 'play' : 'pause'; this.button.dataset.now = now; this.button.setAttribute('aria-label', now === 'play' ? 'Play' : 'Pause'); this.button.title = now === 'play' ? 'Play' : 'Pause'; this.again.title = 'Replay'; }
  set(scene) { this.scene = scene; scene.render(0); this.state = 'idle'; this.label(); }
  play(scene = this.scene) { this.scene = scene; this.held = false; this.state = 'playing'; scene.render(0); this.label(); this.run(); }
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
function tabs(list, pick) {
  const all = $$('[role="tab"]', list), choose = (tab, focus) => { all.forEach(b => { const yes = b === tab; b.setAttribute('aria-selected', yes); b.tabIndex = yes ? 0 : -1; $('#' + b.getAttribute('aria-controls')).classList.toggle('show', yes); }); if (focus) tab.focus(); pick(tab); };
  all.forEach((b, i) => { b.addEventListener('click', () => choose(b)); b.addEventListener('keydown', e => { const to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: all.length - 1 }[e.key]; if (to === undefined) return; e.preventDefault(); choose(all[(to + all.length) % all.length], true); }); });
  $('#' + all[0].getAttribute('aria-controls')).classList.add('show');
}
const demo = $('#demo'), entry = $('.entry', demo), note = $('.note', demo), hero = {};
const player = motion && new Player($('.desk.theirs', demo), $('.controls', demo));
if (motion) for (const id of ['s-agent', 's-cli']) { const s = $('#' + id), tab = $(`[aria-controls="${id}"]`); hero[id] = [[s, entry, note, ...$$(`[data-scene="${id}"]`, demo)], timing(s), p => tab.style.setProperty('--p', p)]; }
/* The entry window belongs to both tabs, and its times follow the tab being played. */
if (motion) for (const id in hero) { const [parts, t, p] = hero[id]; hero[id] = new Scene(demo, parts, t, p); }
tabs($('.tabs', demo), tab => { demo.dataset.tab = tab.getAttribute('aria-controls'); if (motion) { $$('.fly', demo).forEach(f => { f.style.opacity = 0; }); player.play(hero[tab.getAttribute('aria-controls')]); } });
if (motion) player.set(hero['s-agent']);
if (motion) for (const [id, area] of [['s-how', '#how'], ['move', '#move']]) { const s = $('#' + id), box = $(area), p = new Player(s, $('.controls', box)); p.set(new Scene(s, id === 's-how' ? [s, $('.steps', box)] : [s], timing(s))); }

const readers = $('.readers');
tabs($('.who .tabs'), tab => { const scope = tab.id === 't-shell' ? 'shell' : 'command'; readers.dataset.scope = scope; $('caption b', readers).textContent = tab.textContent; });

/* Copy, with a selection to fall back on */
$$('[data-copy]').forEach(b => { const name = b.textContent; b.addEventListener('click', async () => { const pre = $('#' + b.dataset.copy); try { await navigator.clipboard.writeText(pre.textContent); b.textContent = 'Copied'; } catch { getSelection().selectAllChildren(pre); b.textContent = 'Selected'; } setTimeout(() => { b.textContent = name; }, 1600); }); });

const once = new IntersectionObserver(es => es.forEach(e => { if (e.isIntersecting) { once.unobserve(e.target); e.target.classList.add('in'); } }), { rootMargin: '0px 0px -12% 0px' }); $$('.strike').forEach(e => once.observe(e));
const links = $$('.nav nav a'), places = links.map(a => $(a.getAttribute('href')));
const where = () => { let at = -1; places.forEach((p, i) => { if (p.getBoundingClientRect().top < innerHeight * .4) at = i; }); links.forEach((a, i) => { if (i === at) a.setAttribute('aria-current', 'true'); else a.removeAttribute('aria-current'); }); };
addEventListener('scroll', where, { passive: true }); where();
})();
