'use strict';
const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const api = () => window.go.main.App;
let LANG = 'ar';
const AR = n => LANG === 'en' ? String(n) : String(n).replace(/\d/g, d => '٠١٢٣٤٥٦٧٨٩'[d]);
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const S = { cfg: null, surahs: [], cur: { surah: 1, ayah: 1 }, mode: 'surah', page: 1, sel: null, marks: [], day: null, cal: null, cities: [], methods: [], sub: 'surahs', found: [] };

function toast(msg) { const t = $('#toast'); t.textContent = msg; t.hidden = false; clearTimeout(toast.h); toast.h = setTimeout(() => t.hidden = true, 2600); }
async function guard(p, msgEl) { try { const v = await p; return v === null ? true : v; } catch (e) { const m = String(e && e.message || e); if (msgEl) msgEl.textContent = m; else toast(m); return null; } }

/* ---------- tabs ---------- */
$$('.tab').forEach(b => b.onclick = () => {
  $$('.tab').forEach(x => x.classList.toggle('on', x === b));
  $$('.pane').forEach(p => p.classList.toggle('on', p.id === b.dataset.tab));
  ({ hifz: () => window.Hifz && Hifz.load(), adhkar: () => window.Extras && Extras.adhkar(), ramadan: () => window.Extras && Extras.ramadan(), wird: loadWird, prayer: loadPrayer, calendar: () => S.cal || calToday(), radio: loadRadio, settings: loadSettings })[b.dataset.tab]?.();
});

/* ---------- Quran ---------- */
const typeAr = t => t === 'Meccan' ? 'مكية' : 'مدنية';
const surahName = n => LANG === 'en' ? (S.surahs[n - 1]?.englishName || '') : (S.surahs[n - 1]?.name || '').replace(/^سورة\s*/, '');
const WAQF = { '\u06D6': ['w-sli', 'صلى: الوصل أولى'], '\u06D7': ['w-qli', 'قلى: الوقف أولى'], '\u06D8': ['w-m', 'م: وقف لازم'], '\u06D9': ['w-la', 'لا: لا يُوقف عليه'], '\u06DA': ['w-j', 'ج: وقف جائز'], '\u06DB': ['w-mu', 'معانقة'], '\u06DC': ['w-sk', 'سكتة'] };
const CLUSTER = /[^\p{M}]\p{M}*|\p{M}+/gu, WQ = /[\u06D6-\u06DC]/;
S.riw = 'hafs'; S.noteSet = new Set(); S.markSet = new Set(); S.quarters = []; S.sheet = 'tafsir'; S.riwayat = [];
const hafsMode = () => S.riw === 'hafs';

function addPlain(parent, text) {
  if (!S.cfg.colorWaqf) { parent.append(text); return; }
  let buf = '';
  for (const c of text.match(CLUSTER) || []) {
    const m = c.match(WQ);
    if (m) {
      if (buf) { parent.append(buf); buf = ''; }
      const sp = el('span', 'wq ' + WAQF[m[0]][0], c); sp.title = WAQF[m[0]][1]; parent.append(sp);
    } else buf += c;
  }
  if (buf) parent.append(buf);
}
/* text with optional tajweed ranges [start, end, rule] (code-point offsets) */
function addText(parent, text, taj) {
  if (!taj || !taj.length) return addPlain(parent, text);
  const ch = Array.from(text), cls = new Array(ch.length).fill(-1);
  for (const [a, b, r] of taj) for (let i = a; i < b && i < ch.length; i++) cls[i] = r;
  for (let i = 0; i < ch.length;) {
    let j = i; while (j < ch.length && cls[j] === cls[i]) j++;
    const seg = ch.slice(i, j).join('');
    if (cls[i] >= 0 && S.tajRules[cls[i]]) { const sp = el('span', 'tj tj-' + S.tajRules[cls[i]]); addPlain(sp, seg); parent.append(sp); } else addPlain(parent, seg);
    i = j;
  }
}
S.tajRules = []; S.tajOn = false; S.taj = {}; S.follow = true;
async function prepTaj(list) {
  S.tajOn = !!S.cfg.tajweed && hafsMode() && S.tajInstalled;
  if (!S.tajOn) return;
  for (const sn of new Set(list.map(a => a.surah))) if (!S.taj[sn]) S.taj[sn] = (await api().TajweedSurah(sn)) || {};
}
function qLabel(q, juz) {
  const hizb = Math.floor((q - 1) / 4) + 1, k = (q - 1) % 4;
  const part = ['', 'ربع الحزب', 'نصف الحزب', 'ثلاثة أرباع الحزب'][k];
  return (k === 0 && hizb % 2 === 1 ? `الجزء ${AR(juz)} · ` : '') + (part ? `${part} ${AR(hizb)}` : `الحزب ${AR(hizb)}`);
}

async function initQuran() {
  const ready = await api().QuranReady();
  if (!ready) { $('#setup').hidden = false; $('#reader').hidden = true; $('#index').hidden = true; return; }
  $('#setup').hidden = true; $('#reader').hidden = false; $('#index').hidden = false;
  S.surahs = await api().Surahs();
  if (window.i18nRefresh) i18nRefresh();
  S.tajInstalled = await api().TajweedInstalled();
  if (!S.tajRules.length) { S.tajLegend = (await api().TajweedLegend()) || []; S.tajRules = S.tajLegend.map(x => x.id); }
  buildTajLegend();
  S.marks = (await api().Bookmarks()) || [];
  S.riwayat = await api().Riwayat();
  fillRiw();
  S.riw = S.cfg.riwaya || 'hafs';
  if (!S.riwayat.find(r => r.id === S.riw && r.installed)) S.riw = 'hafs';
  $('#riw').value = S.riw; await applyRiwaya(); await refreshFlags();
  const last = await api().LastRead();
  renderIndex();
  openSurah(last.surah, last.ayah);
}
async function refreshFlags() {
  S.marks = (await api().Bookmarks()) || [];
  const rk = (r, s2, a2) => (r && r !== 'hafs' ? r + ':' : '') + s2 + ':' + a2;
  S.rk = rk;
  S.markSet = new Set(S.marks.map(m => rk(m.riwaya, m.surah, m.ayah)));
  S.noteSet = new Set((await api().NoteKeys()) || []);
  $$('.ay').forEach(flagNode);
}
function flagNode(n) { const k = S.rk(S.riw, n.dataset.s, n.dataset.n); n.classList.toggle('bm', S.markSet.has(k)); n.classList.toggle('hasnote', S.noteSet.has(k)); }

$('#dl').onclick = async () => {
  $('#dl').disabled = true; $('#dlmsg').textContent = 'جاري التحميل…';
  const r = await guard(api().DownloadQuran(), $('#dlmsg'));
  $('#dl').disabled = false;
  if (r !== null) initQuran();
};

/* riwayat */
function fillRiw() {
  const sel = $('#riw'); sel.textContent = '';
  for (const r of S.riwayat) sel.add(new Option(r.name + (r.installed ? '' : ' ⬇'), r.id));
}
async function applyRiwaya() {
  const r = S.riwayat.find(x => x.id === S.riw) || { name: '' };
  $('#reader').classList.toggle('riw', !hafsMode());
  S.quarters = (await api().QuarterStarts(S.riw)) || [];
  const note = $('#riw-note');
  note.hidden = hafsMode();
  if (!hafsMode()) note.textContent = `${r.name}: ترقيم الآيات حسب هذه الرواية، وصفحات المصحف غير متاحة فيها.` + (r.mapped ? '' : ' التفسير والصوت غير متاحين لأن آياتها غير مربوطة بأرقام حفص.') + (r.font ? '' : ' لأفضل عرض اختر ملف الخط من الإعدادات.');
  if (!hafsMode()) S.mode = 'surah';
  const b64 = await api().FontData(S.riw);
  let fam = '';
  if (b64) {
    try {
      const bytes = Uint8Array.from(atob(b64), c => c.charCodeAt(0));
      const f = new FontFace('QF-' + S.riw, bytes.buffer); await f.load(); document.fonts.add(f); fam = `'QF-${S.riw}', `;
    } catch (e) { toast('تعذّر تحميل ملف الخط'); }
  }
  document.documentElement.style.setProperty('--qfont', fam + 'var(--quran)');
}
async function switchRiw(id) {
  const r = S.riwayat.find(x => x.id === id); if (!r) return false;
  if (!r.installed) {
    toast(`جاري تحميل ${r.name}…`);
    if (await guard(api().DownloadRiwaya(id)) === null) return false;
    S.riwayat = await api().Riwayat(); fillRiw();
  }
  S.riw = id; $('#riw').value = id; S.cfg.riwaya = id; api().SaveConfig(S.cfg);
  await applyRiwaya(); await refreshFlags(); renderIndex();
  return true;
}
$('#riw').onchange = async e => { const old = S.riw; if (!(await switchRiw(e.target.value))) { e.target.value = old; return; } openSurah(S.cur.surah); };
/* open a verse of any riwaya, switching to it first when needed */
async function openAt(riw, surah, ayah) {
  $('.tab[data-tab="quran"]').click();
  if ((riw || 'hafs') !== S.riw && !(await switchRiw(riw || 'hafs'))) return;
  openSurah(surah, ayah);
}
window.openAt = openAt;

/* rendering */
function render(ayahs, focus) {
  const box = $('#text'); box.textContent = '';
  const leaf = el('div', 'leaf'); box.append(leaf);
  let p = null, lastQ = 0;
  for (const a of ayahs) {
    if (a.n === 1) {
      const info = S.surahs[a.surah - 1];
      const h = el('div', 'sura'); h.append(el('b', '', info.name));
      h.append(el('small', '', `${typeAr(info.type)} · ${AR(hafsMode() ? info.count : ayahs.length)} آية`));
      leaf.append(h);
      if (a.surah !== 1 && a.surah !== 9) leaf.append(el('div', 'basmala', 'بِسْمِ ٱللَّهِ ٱلرَّحْمَٰنِ ٱلرَّحِيمِ'));
      p = el('p'); leaf.append(p);
    }
    if (!p) { p = el('p'); leaf.append(p); }
    if (a.q && a.q !== lastQ) { if (lastQ) p.append(el('span', 'qb', qLabel(a.q, a.juz))); lastQ = a.q; }
    const s = el('span', 'ay'); s.dataset.s = a.surah; s.dataset.n = a.n; s.dataset.p = a.page || 0;
    addText(s, a.text + ' ', S.tajOn ? (S.taj[a.surah] || {})[a.n] : null);
    if (a.sajda) s.append(el('span', 'sajda', '۩ '));
    s.append(el('i', 'no', AR(a.n)));
    s.append(document.createTextNode(' '));
    flagNode(s);
    p.append(s);
  }
  S.view = ayahs[0]?.page || 1;
  const first = ayahs[0];
  $('#title').textContent = S.mode === 'page' ? `صفحة ${AR(S.page)}` : surahName(S.cur.surah);
  $('#subtitle').textContent = first && first.juz ? ` · الجزء ${AR(first.juz)}${first.q ? ' · الحزب ' + AR(Math.floor((first.q - 1) / 4) + 1) : ''}` : '';
  $('#mode').textContent = S.mode === 'page' ? 'عرض السورة' : 'عرض الصفحة';
  if (focus) { const t = $(`.ay[data-s="${focus.surah}"][data-n="${focus.ayah}"]`); if (t) { select(t); t.scrollIntoView({ block: 'center' }); } }
  else box.scrollTop = 0;
}
async function openSurah(n, ayah) {
  S.mode = 'surah'; S.cur = { surah: n, ayah: ayah || 1 };
  const list = (await api().CorpusSurah(S.riw, n)) || [];
  await prepTaj(list);
  render(list, ayah > 1 ? { surah: n, ayah } : null);
  if (hafsMode()) api().SetLastRead(n, ayah || 1);
}
async function openPage(p) {
  if (!hafsMode()) return toast('التنقل بالصفحة متاح في رواية حفص');
  S.mode = 'page'; S.page = Math.min(604, Math.max(1, p));
  const list = await api().GetPage(S.page);
  await prepTaj(list);
  if (list.length) S.cur = { surah: list[0].surah, ayah: list[0].n };
  render(list);
  if (list.length) api().SetLastRead(list[0].surah, list[0].n);
}
function select(node) {
  $$('.ay.sel').forEach(x => x.classList.remove('sel'));
  node.classList.add('sel', 'rev');
  S.sel = { surah: +node.dataset.s, ayah: +node.dataset.n };
  S.cur = { ...S.sel };
  $('#asel').textContent = `${surahName(S.sel.surah)} : ${AR(S.sel.ayah)}`;
  $('#actions').hidden = false;
  if (hafsMode()) api().SetLastRead(S.sel.surah, S.sel.ayah);
  refreshSheet();
}
$('#text').addEventListener('click', e => { const t = e.target.closest('.ay'); if (t) select(t); });

/* automatic reading position: the first ayah visible when scrolling stops */
let posTimer;
$('#text').addEventListener('scroll', () => {
  clearTimeout(posTimer);
  posTimer = setTimeout(() => {
    if (!hafsMode()) return;
    const top = $('#text').getBoundingClientRect().top + 30;
    for (const n of $$('.ay')) if (n.getBoundingClientRect().bottom > top) { api().SetLastRead(+n.dataset.s, +n.dataset.n); break; }
  }, 700);
});

$('#prev').onclick = () => S.mode === 'page' ? openPage(S.page - 1) : openSurah(Math.max(1, S.cur.surah - 1));
$('#next').onclick = () => S.mode === 'page' ? openPage(S.page + 1) : openSurah(Math.min(114, S.cur.surah + 1));
$('#mode').onclick = async () => {
  if (S.mode === 'surah') { const a = (await api().GetSurah(S.cur.surah)).find(x => x.n === S.cur.ayah); openPage(a ? a.page : 1); }
  else openSurah(S.cur.surah, S.cur.ayah);
};
$('#focus').onclick = () => { document.body.classList.toggle('focus'); $('#focus').textContent = document.body.classList.contains('focus') ? 'خروج' : 'تركيز'; };

function buildTajLegend() {
  const box = $('#taj-legend'); if (!box) return; box.textContent = '';
  (S.tajLegend || []).forEach(r => { const d = el('div', 'lgt'); d.append(el('span', 'tj tj-' + r.id, '●'), ' ' + r.name); box.append(d); });
}
const reopen = () => S.mode === 'page' ? openPage(S.page) : openSurah(S.cur.surah, S.cur.ayah);

/* reading comfort */
function applyReading() {
  const r = document.documentElement.style, c = S.cfg;
  r.setProperty('--fs', (c.fontSize || 30) + 'px'); r.setProperty('--lh', c.lineHeight || 2.4); r.setProperty('--pw', (c.pageWidth || 860) + 'px');
  document.body.classList.toggle('warm', !!c.warm);
  applyTheme();
}
function applyTheme() {
  let t = S.cfg.theme || 'night';
  if (t === 'auto') { const h = new Date().getHours(); t = h >= 6 && h < 18 ? 'paper' : 'night'; }
  document.documentElement.dataset.theme = t;
}
setInterval(() => { if (S.cfg && S.cfg.theme === 'auto') applyTheme(); }, 600000);
const saveCfg = () => api().SaveConfig(S.cfg);
$('#fmt').onclick = () => {
  const pop = $('#fmt-pop'); pop.hidden = !pop.hidden; $('#waqf-pop').hidden = true;
  if (!pop.hidden) { $('#f-size').value = S.cfg.fontSize; $('#f-lh').value = S.cfg.lineHeight; $('#f-width').value = S.cfg.pageWidth; $('#f-theme').value = S.cfg.theme; $('#f-warm').checked = !!S.cfg.warm; $('#f-waqf').checked = !!S.cfg.colorWaqf; $('#f-taj').checked = !!S.cfg.tajweed; $('#f-follow').checked = S.follow; }
};
$('#waqf-help').onclick = () => { $('#waqf-pop').hidden = !$('#waqf-pop').hidden; $('#fmt-pop').hidden = true; };
// Close reading popovers when the user clicks anywhere outside them.
document.addEventListener('pointerdown', e => {
  if (e.target.closest('#waqf-pop, #fmt-pop, #waqf-help, #fmt')) return;
  $('#waqf-pop').hidden = true;
  $('#fmt-pop').hidden = true;
});
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') {
    $('#waqf-pop').hidden = true;
    $('#fmt-pop').hidden = true;
  }
});
$('#f-size').oninput = e => { S.cfg.fontSize = +e.target.value; applyReading(); };
$('#f-lh').oninput = e => { S.cfg.lineHeight = +e.target.value; applyReading(); };
$('#f-width').oninput = e => { S.cfg.pageWidth = +e.target.value; applyReading(); };
$('#f-size').onchange = $('#f-lh').onchange = $('#f-width').onchange = saveCfg;
$('#f-theme').onchange = e => { S.cfg.theme = e.target.value; applyReading(); saveCfg(); };
$('#f-warm').onchange = e => { S.cfg.warm = e.target.checked; applyReading(); saveCfg(); };
$('#f-waqf').onchange = e => { S.cfg.colorWaqf = e.target.checked; saveCfg(); reopen(); };
$('#f-taj').onchange = async e => {
  if (e.target.checked && !S.tajInstalled) {
    toast('جاري تحميل بيانات التجويد…');
    if (await guard(api().DownloadTajweed()) === null) { e.target.checked = false; return; }
    S.tajInstalled = true;
  }
  S.cfg.tajweed = e.target.checked; saveCfg(); reopen();
};
$('#f-follow').onchange = e => { S.follow = e.target.checked; };
function setFont(px) { S.cfg.fontSize = Math.max(18, Math.min(72, px)); applyReading(); saveCfg(); }

/* actions on the selected ayah */
$('#a-play').onclick = () => S.sel && guard(api().PlayRecitation(S.riw, S.sel.surah, S.sel.ayah, S.sel.ayah));
$('#a-from').onclick = () => S.sel && guard(api().PlayRecitation(S.riw, S.sel.surah, S.sel.ayah, 0));
$('#a-stop').onclick = () => api().StopAudio();
$('#a-rep').onclick = () => S.sel && guard(api().PlayRepeat(S.riw, S.sel.surah, S.sel.ayah, S.sel.ayah, +$('#a-times').value || 1));
$('#hide-mode').onclick = () => { const on = $('#text').classList.toggle('hifz'); $('#hide-mode').textContent = on ? 'إظهار الآيات' : 'وضع الحفظ'; $$('.ay.rev').forEach(x => x.classList.remove('rev')); if (on) toast('اضغط على الآية لإظهارها'); };
$('#b-done').onclick = async () => {
  const n = $('.ay.sel'); const p = n ? +n.dataset.p : S.view;
  renderWird(await api().MarkPages(p, p)); toast(`تم تسجيل صفحة ${AR(p)} في وردك`);
};
$('#a-dl').onclick = async () => {
  if (!S.sel) return;
  if (await guard(api().DownloadAudio(S.riw, S.sel.surah, S.sel.surah)) !== null) toast('بدأ تنزيل السورة. تابع التقدم من تبويب الراديو');
};
$('#a-bm').onclick = async () => {
  if (!S.sel) return;
  const added = await api().ToggleBookmark(S.riw, S.sel.surah, S.sel.ayah);
  await refreshFlags(); toast(added ? 'تمت إضافة الإشارة' : 'تم حذف الإشارة');
  if (S.sub === 'marks') renderIndex();
};
$('#a-copy').onclick = () => {
  const n = $('.ay.sel'); if (!n) return;
  const txt = n.textContent.replace(/\s*[٠-٩]+\s*$/, '').trim() + ` (${surahName(S.sel.surah)}: ${AR(S.sel.ayah)})`;
  navigator.clipboard.writeText(txt).then(() => toast('تم النسخ'), () => toast('تعذّر النسخ'));
};
$('#a-note').onclick = () => openSheet('note');
$('#a-sim').onclick = () => openSheet('sim');
$('#a-occ').onclick = () => openSheet('occ');
$('#a-tafsir').onclick = () => openSheet('tafsir');
$('#a-hifz').onclick = () => openSheet('hifz');

/* study sheet: tafsir, note, similar ayahs, repeated places, memorise */
function closeSheet() { $('#sheet').hidden = true; }
$('#sheet-x').onclick = closeSheet;
$$('#sheet-tabs button').forEach(b => b.onclick = () => openSheet(b.dataset.sh));
function openSheet(name) {
  if (!S.sel) return toast('اختر آية أولًا');
  S.sheet = name; $('#sheet').hidden = false;
  $$('#sheet-tabs button').forEach(b => b.classList.toggle('on', b.dataset.sh === name));
  refreshSheet();
}
function refreshSheet() {
  if ($('#sheet').hidden || !S.sel) return;
  const body = $('#sheet-body'); body.textContent = '';
  ({ tafsir: sheetTafsir, note: sheetNote, sim: sheetSimilar, occ: sheetOcc, hifz: sheetHifz })[S.sheet](body);
}
async function sheetTafsir(body) {
  if (!S.editions) S.editions = await api().Editions();
  const sel = el('select'); S.editions.forEach(e => sel.add(new Option((e.kind === 'tafsir' ? 'تفسير: ' : 'ترجمة: ') + e.name, e.id)));
  sel.value = S.edId || S.editions[0].id; const out = el('div', 'sh-text');
  const show = async () => {
    S.edId = sel.value; out.textContent = ''; const ed = S.editions.find(e => e.id === sel.value);
    if (!ed.installed) {
      const b = el('button', 'primary', `تحميل «${ed.name}» (مرة واحدة)`);
      b.onclick = async () => { b.disabled = true; b.textContent = 'جاري التحميل…'; if (await guard(api().DownloadEdition(ed.id)) !== null) { S.editions = await api().Editions(); show(); } else { b.disabled = false; b.textContent = 'أعد المحاولة'; } };
      out.append(b); return;
    }
    out.dir = /^(ar|ur)\./.test(ed.id) ? 'rtl' : 'ltr';
    out.textContent = (await api().AyahExtra(S.riw, ed.id, S.sel.surah, S.sel.ayah)) || 'لا يوجد نص لهذه الآية';
  };
  sel.onchange = show; body.append(sel, out); show();
}
async function sheetNote(body) {
  const { surah, ayah } = S.sel;
  const ta = el('textarea'); ta.rows = 4; ta.placeholder = 'اكتب ملاحظتك على هذه الآية…'; ta.value = await api().GetNote(S.riw, surah, ayah);
  const save = el('button', 'primary', 'حفظ الملاحظة'), del = el('button', '', 'حذف');
  const done = async () => { await refreshFlags(); if (S.sub === 'notes') renderIndex(); };
  save.onclick = async () => { await api().SetNote(S.riw, surah, ayah, ta.value); await done(); toast('تم الحفظ'); };
  del.onclick = async () => { await api().SetNote(S.riw, surah, ayah, ''); ta.value = ''; await done(); toast('تم الحذف'); };
  body.append(ta, el('div', 'row'));
  body.lastChild.append(save, del);
}
function diffLine(label, words) {
  const d = el('div', 'dl'); d.append(el('b', '', label));
  words.forEach(w => { const s = el('span', w.d ? 'df' : '', w.t); d.append(s, ' '); }); return d;
}
async function sheetSimilar(body) {
  body.append(el('p', 'muted', 'بحث نصّي عن الآيات التي تشترك مع هذه الآية في أغلب كلماتها، وليس قائمة المتشابهات المعتمدة عند علماء الفن. الكلمات المختلفة مظلّلة.'));
  const hits = (await api().SimilarAyahs(S.riw, S.sel.surah, S.sel.ayah)) || [];
  if (!hits.length) return body.append(el('p', '', 'لم أجد آيات مشابهة بدرجة كافية.'));
  for (const h of hits) {
    const box = el('div', 'simbox');
    const head = el('a', 'lnk', `${surahName(h.surah)} : ${AR(h.n)} — تشابه ${AR(h.score)}٪`); head.onclick = () => openSurah(h.surah, h.n);
    box.append(head, diffLine('هذه: ', h.target), diffLine('تلك: ', h.words)); body.append(box);
  }
}
async function sheetOcc(body) {
  const occ = (await api().Occurrences(S.riw, S.sel.surah, S.sel.ayah)) || [];
  if (occ.length < 2) return body.append(el('p', '', 'لا تتكرر هذه الآية بنصّها في موضع آخر من القرآن. جرّب «آيات متشابهة» لمواضع التشابه الجزئي.'));
  body.append(el('p', 'muted', `تتكرر هذه الآية ${AR(occ.length)} مرة. قارن ما قبلها وما بعدها في كل موضع:`));
  for (const o of occ) {
    const box = el('div', 'simbox' + (o.ayah.surah === S.sel.surah && o.ayah.n === S.sel.ayah ? ' cur' : ''));
    const head = el('a', 'lnk', `${surahName(o.ayah.surah)} : ${AR(o.ayah.n)}`); head.onclick = () => openSurah(o.ayah.surah, o.ayah.n);
    box.append(head);
    if (o.prev) box.append(el('div', 'ctx', `قبلها (${AR(o.prev.n)}): ${o.prev.text}`));
    box.append(el('div', 'ctx here', o.ayah.text));
    if (o.next) box.append(el('div', 'ctx', `بعدها (${AR(o.next.n)}): ${o.next.text}`));
    body.append(box);
  }
}
async function sheetHifz(body) {
  const { surah, ayah } = S.sel, max = S.surahs[surah - 1].count;
  const mk = (lbl, v) => { const i = el('input'); i.type = 'number'; i.min = 1; i.max = 1000; i.value = v; const l = el('label', '', lbl); l.append(i); return [l, i]; };
  const [l1, from] = mk('من آية', ayah), [l2, to] = mk('إلى آية', ayah), [l3, each] = mk('تكرار كل آية', 3), [l4, whole] = mk('تكرار المقطع', 3);
  const r1 = el('div', 'row'); r1.append(l1, l2);
  const r2 = el('div', 'row'); r2.append(l3, l4);
  const range = () => [Math.max(1, +from.value || 1), Math.min(max, +to.value || +from.value || 1)];
  const add = el('button', 'primary', 'أضِف للمراجعة'), listen = el('button', '', 'استمع بالتكرار'), test = el('button', '', 'اخبر نفسي (إخفاء واسترجاع)'), rec = el('button', '', 'سجّل صوتي');
  add.onclick = async () => { const [f, t] = range(); const r = await guard(api().AddUnit(S.riw, surah, f, t)); if (r) toast('أُضيف المقطع إلى مراجعتك'); };
  listen.onclick = () => { const [f, t] = range(); guard(api().PlayHifz(S.riw, surah, f, t, +each.value || 1, +whole.value || 1)); };
  test.onclick = () => { const [f, t] = range(); goHifz('recall', { riwaya: S.riw, surah, from: f, to: t }); };
  rec.onclick = () => goHifz('record', { riwaya: S.riw, surah, ayah });
  const r3 = el('div', 'row'); r3.append(add, listen, test, rec);
  body.append(el('p', 'muted', `${surahName(surah)} — حدّد المقطع الذي تحفظه (السورة فيها ${AR(max)} آية).`), r1, r2, r3);
}

/* index pane */
$$('.sub button').forEach(b => b.onclick = () => { S.sub = b.dataset.sub; renderIndex(); });
function li(cls) { return el('li', cls || ''); }
function highlight(text, spans) {
  const chars = Array.from(text), frag = document.createDocumentFragment(); let pos = 0;
  const merged = [];
  for (const sp of [...spans].sort((a, b) => a[0] - b[0])) {
    if (merged.length && sp[0] <= merged[merged.length - 1][1]) merged[merged.length - 1][1] = Math.max(merged[merged.length - 1][1], sp[1]); else merged.push([...sp]);
  }
  for (const [a, b] of merged) { if (a > pos) frag.append(chars.slice(pos, a).join('')); frag.append(el('mark', '', chars.slice(a, b).join(''))); pos = b; }
  if (pos < chars.length) frag.append(chars.slice(pos).join(''));
  return frag;
}
async function renderIndex() {
  $$('.sub button').forEach(b => b.classList.toggle('on', b.dataset.sub === S.sub));
  const ul = $('#list'); ul.textContent = '';
  if (S.sub === 'surahs') for (const s of S.surahs) {
    const x = li(); x.append(el('span', 'num', AR(s.number)), el('span', 'ar grow', s.name.replace(/^سورة\s*/, '')), el('small', '', `${typeAr(s.type)} · ${AR(s.count)}`));
    x.onclick = () => openSurah(s.number); ul.append(x);
  }
  if (S.sub === 'juz') for (const a of (await api().JuzStartsOf(S.riw)) || []) {
    const x = li(); x.append(el('span', 'num', AR(a.juz)), el('span', 'ar grow', `الجزء ${AR(a.juz)}`), el('small', '', `${surahName(a.surah)} : ${AR(a.n)}`));
    x.onclick = () => openSurah(a.surah, a.n); ul.append(x);
  }
  if (S.sub === 'hizb') for (let h = 1; h <= 60; h++) {
    const q = S.quarters[(h - 1) * 4]; if (!q) continue;
    const x = li('col'); const top = el('div', 'hz'); top.append(el('span', 'num', AR(h)), el('span', 'ar grow', `الحزب ${AR(h)}`), el('small', '', `${surahName(q.surah)} : ${AR(q.n)}`));
    top.onclick = () => openSurah(q.surah, q.n);
    const row = el('div', 'qrow');
    [[1, 'ربع'], [2, 'نصف'], [3, '¾']].forEach(([k, name]) => { const qq = S.quarters[(h - 1) * 4 + k]; if (!qq) return; const b = el('button', '', name); b.title = `${surahName(qq.surah)} : ${AR(qq.n)}`; b.onclick = () => openSurah(qq.surah, qq.n); row.append(b); });
    x.append(top, row); ul.append(x);
  }
  if (S.sub === 'go') renderGo(ul);
  if (S.sub === 'marks') {
    const mine = S.marks.filter(m => (m.riwaya || 'hafs') === S.riw);
    if (!mine.length) ul.append(el('li', 'empty', 'لا توجد إشارات بعد. اضغط على آية ثم «إشارة».'));
    for (const m of mine) { const x = li(); x.append(el('span', 'ar grow', `${surahName(m.surah)} : ${AR(m.ayah)}`)); x.onclick = () => openSurah(m.surah, m.ayah); ul.append(x); }
  }
  if (S.sub === 'notes') {
    const notes = (await api().NotesList()) || [];
    if (!notes.length) ul.append(el('li', 'empty', 'لا توجد ملاحظات بعد. اضغط على آية ثم «ملاحظة».'));
    for (const n of notes) { const x = li('col'); const tag = n.riwaya ? ({ warsh: ' (ورش)', qalun: ' (قالون)' })[n.riwaya] || '' : ''; x.append(el('small', '', `${surahName(n.surah)} : ${AR(n.ayah)}${tag}`), el('span', 'snip', n.text)); x.onclick = () => openAt(n.riwaya, n.surah, n.ayah); ul.append(x); }
  }
  if (S.sub === 'found') {
    if (!S.found.length) ul.append(el('li', 'empty', 'لا نتائج'));
    else ul.append(el('li', 'empty', `${AR(S.found.length)} نتيجة`));
    for (const h of S.found) {
      const a = h.ayah, x = li('col'); const sn = el('span', 'snip'); sn.append(highlight(a.text, h.spans || []));
      x.append(el('small', '', `${surahName(a.surah)} : ${AR(a.n)}${h.loose ? ' (بعد تجاهل الألف والهمزة)' : ''}`), sn);
      x.onclick = () => openSurah(a.surah, a.n); ul.append(x);
    }
  }
}
function renderGo(ul) {
  const box = el('li', 'goform');
  const num = (ph, max, w) => { const i = el('input'); i.type = 'number'; i.min = 1; i.max = max; i.placeholder = ph; if (w) i.style.width = w; return i; };
  const sSel = el('select'); S.surahs.forEach(s => sSel.add(new Option(`${AR(s.number)}. ${s.name.replace(/^سورة\s*/, '')}`, s.number)));
  const ay = num('الآية', 286, '80px'), g1 = el('button', 'primary', 'اذهب');
  g1.onclick = () => openSurah(+sSel.value, +ay.value || 1);
  const juz = num('الجزء ١–٣٠', 30), g2 = el('button', '', 'اذهب');
  g2.onclick = async () => { const j = +juz.value; const st = ((await api().JuzStartsOf(S.riw)) || [])[j - 1]; if (!st) return toast('رقم الجزء من ١ إلى ٣٠'); openSurah(st.surah, st.n); };
  const hz = num('الحزب ١–٦٠', 60), qs = el('select'); ['أول الحزب', 'ربع الحزب', 'نصف الحزب', 'ثلاثة أرباعه'].forEach((t, i) => qs.add(new Option(t, i)));
  const g3 = el('button', '', 'اذهب'); g3.onclick = () => { const q = S.quarters[((+hz.value || 0) - 1) * 4 + +qs.value]; if (!q) return toast('رقم الحزب من ١ إلى ٦٠'); openSurah(q.surah, q.n); };
  const pg = num('الصفحة ١–٦٠٤', 604), g4 = el('button', '', 'اذهب'); g4.onclick = () => { const p = +pg.value; if (p < 1 || p > 604) return toast('رقم الصفحة من ١ إلى ٦٠٤'); openPage(p); };
  const row = (l, ...c) => { const r = el('div', 'gorow'); r.append(el('b', '', l), ...c); return r; };
  box.append(row('سورة وآية', sSel, ay, g1), row('جزء', juz, g2), row('حزب', hz, qs, g3), row('صفحة', pg, g4));
  ul.append(box);
}
$('#q').addEventListener('keydown', async e => {
  if (e.key !== 'Enter') return;
  const raw = e.target.value.trim().replace(/[٠-٩]/g, d => '٠١٢٣٤٥٦٧٨٩'.indexOf(d));
  const m = raw.match(/^(\d{1,3})\s*[:\/]\s*(\d{1,3})$/);
  if (m) return openSurah(Math.min(114, +m[1]), +m[2]);
  if (!raw) return;
  S.found = (await api().Search(raw, $('#qmode').value, S.riw)) || [];
  $('[data-sub="found"]').hidden = false; S.sub = 'found'; renderIndex();
});

/* ---------- Prayer ---------- */
async function loadPrayer() {
  const d = S.day = await api().Prayer();
  $('#p-hijri').textContent = AR(d.hijri); $('#p-greg').textContent = AR(d.greg);
  $('#p-city').textContent = d.city; $('#p-next').textContent = d.nextName;
  $('#q-deg').textContent = AR(Math.round(d.qibla)) + '°';
  $('#needle').style.transform = `rotate(${d.qibla}deg)`;
  const ul = $('#p-list'); ul.textContent = '';
  for (const it of d.items) {
    const li = el('li', (it.key === 'sunrise' ? 'sun ' : '') + (it.key === d.nextKey ? 'on' : ''));
    li.append(el('span', '', it.name), el('span', '', AR(it.time))); ul.append(li);
  }
  const st = await api().AdhanStatus(); $('#adhan-warn').hidden = st.ready;
  tick();
}
function tick() {
  const d = S.day; if (!d) return;
  let s = d.nextUnix - Math.floor(Date.now() / 1000);
  if (s <= 0) { if (!tick.busy) { tick.busy = true; setTimeout(() => { tick.busy = false; loadPrayer(); }, 1500); } return; }
  const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60), x = s % 60;
  $('#p-count').textContent = AR([h, m, x].map(n => String(n).padStart(2, '0')).join(':'));
}
setInterval(() => { if ($('#prayer').classList.contains('on')) tick(); }, 1000);
if (window.runtime && runtime.EventsOn) runtime.EventsOn('playing', ev => {
  $$('.ay.playing').forEach(x => x.classList.remove('playing'));
  if (!ev || !ev.surah || (ev.riwaya || 'hafs') !== S.riw) return;
  const n = $(`.ay[data-s="${ev.surah}"][data-n="${ev.ayah}"]`); if (!n) return;
  n.classList.add('playing');
  if (S.follow) { const b = $('#text').getBoundingClientRect(), r = n.getBoundingClientRect(); if (r.top < b.top + 40 || r.bottom > b.bottom - 40) n.scrollIntoView({ block: 'center', behavior: 'smooth' }); }
});
if (window.runtime && runtime.EventsOn) runtime.EventsOn('adhan', n => { toast('حان الآن موعد أذان ' + n); if ($('#prayer').classList.contains('on')) loadPrayer(); });

$('#warn-go').onclick = async () => { const p = await guard(api().ChooseAdhan('main')); if (p) { toast('تم حفظ ملف الأذان'); loadPrayer(); } };

/* ---------- Calendar ---------- */
const DAYS = ['السبت', 'الأحد', 'الاثنين', 'الثلاثاء', 'الأربعاء', 'الخميس', 'الجمعة'];
async function calToday() { const t = await api().HijriToday(); calShow(t.year, t.month); }
async function calShow(y, m) {
  const g = S.cal = await guard(api().HijriMonth(y, m)); if (!g) return;
  $('#c-month').textContent = `${g.monthName} ${AR(g.year)} هـ`; $('#c-greg').textContent = g.gregRange;
  const grid = $('#grid'); grid.textContent = '';
  DAYS.forEach(d => grid.append(el('div', 'h', d)));
  const lead = (g.startWeekday + 1) % 7;
  for (let i = 0; i < lead; i++) grid.append(el('div'));
  const ev = $('#c-events'); ev.textContent = '';
  for (const d of g.days) {
    const c = el('div', 'cell' + (d.today ? ' today' : '') + (d.event ? ' ev' : '')); c.append(el('b', '', AR(d.h)), el('small', '', AR(d.g)));
    if (d.event) { c.title = d.event; ev.append(el('li', '', `${AR(d.h)} ${g.monthName}: ${d.event}`)); }
    grid.append(c);
  }
}
$('#c-prev').onclick = () => S.cal && (S.cal.month === 1 ? calShow(S.cal.year - 1, 12) : calShow(S.cal.year, S.cal.month - 1));
$('#c-next').onclick = () => S.cal && calShow(S.cal.month === 12 ? S.cal.year + 1 : S.cal.year, S.cal.month === 12 ? 1 : S.cal.month + 1);
$('#c-today').onclick = calToday;
$('#cv-g-go').onclick = async () => {
  const v = $('#cv-g').value; if (!v) return;
  const [y, m, d] = v.split('-').map(Number); const r = await guard(api().GregToHijri(y, m, d), $('#cv-g-out'));
  if (r) $('#cv-g-out').textContent = AR(r.text) + (r.event ? ' — ' + r.event : '');
};
$('#cv-h-go').onclick = async () => {
  const r = await guard(api().HijriToGreg(+$('#cv-hy').value, +$('#cv-hm').value, +$('#cv-hd').value), $('#cv-h-out'));
  if (r) $('#cv-h-out').textContent = AR(r.greg);
};

/* ---------- Radio ---------- */
async function loadRadio() {
  const st = await api().Stations(); const ul = $('#stations'); ul.textContent = '';
  for (const s of st) {
    const li = el('li'); li.append(el('span', '', s.name));
    const acts = el('div', 'acts'); const play = el('button', 'primary', 'تشغيل');
    play.onclick = async () => { if (await guard(api().PlayStation(s.id), $('#r-msg')) !== null) { $('#r-msg').textContent = ''; setTimeout(refreshNow, 800); } };
    const del = el('button', '', 'حذف'); del.onclick = async () => { S.cfg.stations = S.cfg.stations.filter(x => x.id !== s.id); await api().SaveConfig(S.cfg); loadRadio(); };
    acts.append(play, del); li.append(acts); ul.append(li);
  }
  const rs = $('#rc-reciter'); if (!rs.options.length) {
    for (const r of await api().Reciters()) rs.add(new Option(r.name, r.id));
    for (const s of S.surahs) $('#rc-surah').add(new Option(`${AR(s.number)}. ${s.name.replace(/^سورة\s*/, '')}`, s.number));
  }
  rs.value = await api().CurrentReciter(S.riw); refreshNow();
  if (window.Extras) Extras.radioInit();
}
async function refreshNow() { $('#now').textContent = (await api().NowPlaying()) || 'لا شيء يعمل'; }
$('#r-stop').onclick = async () => { await api().StopAudio(); refreshNow(); };
$('#r-add').onclick = async () => {
  const name = $('#r-name').value.trim(), url = $('#r-url').value.trim();
  if (!name || !/^https?:\/\//.test(url)) return toast('اكتب الاسم ورابطًا يبدأ بـ http');
  S.cfg.stations.push({ id: 'u' + Date.now(), name, url }); await api().SaveConfig(S.cfg);
  $('#r-name').value = $('#r-url').value = ''; loadRadio();
};
$('#rc-reciter').onchange = async e => { if (await guard(api().SetReciter(e.target.value)) !== null) { S.cfg = await api().GetConfig(); toast('تم اختيار القارئ'); } };
$('#rc-play').onclick = async () => {
  if (!S.surahs.length) return toast('حمّل المصحف أولًا من تبويب المصحف');
  if (await guard(api().PlayRecitation(S.riw, +$('#rc-surah').value, +$('#rc-from').value || 1, 0), $('#r-msg')) !== null) { $('#r-msg').textContent = ''; setTimeout(refreshNow, 800); }
};

/* ---------- Settings (any country) ---------- */
const OTHER = '__other__';
function fillCountries() {
  const sel = $('#s-country'); sel.textContent = '';
  [...new Set(S.cities.map(c => c.country))].forEach(c => sel.add(new Option(c, c)));
  sel.add(new Option('مكان آخر (إدخال يدوي)', OTHER));
}
function fillCities(country, keep) {
  const sel = $('#s-city'); sel.textContent = '';
  S.cities.filter(c => c.country === country).forEach(c => sel.add(new Option(c.name, c.name)));
  if (keep) sel.value = keep;
}
function applyCity() {
  const c = S.cities.find(x => x.country === $('#s-country').value && x.name === $('#s-city').value); if (!c) return;
  $('#s-lat').value = c.lat; $('#s-lon').value = c.lon; $('#s-tz').value = c.timezone; $('#s-cityname').value = c.name; $('#s-method').value = c.method; syncAngles();
}
function syncAngles() {
  const m = S.methods.find(x => x.id === $('#s-method').value); if (!m) return;
  const custom = m.id === 'custom';
  $('#s-fajr').disabled = $('#s-isha').disabled = !custom;
  if (!custom) { $('#s-fajr').value = m.fajr; $('#s-isha').value = m.ishaMins ? '' : m.isha; $('#s-isha').placeholder = m.ishaMins ? `+${m.ishaMins} دقيقة` : ''; }
}
$('#s-country').onchange = () => { const v = $('#s-country').value; $('#s-city').disabled = v === OTHER; if (v !== OTHER) { fillCities(v); applyCity(); } };
$('#s-city').onchange = applyCity;
$('#s-method').onchange = syncAngles;
async function loadSettings() {
  const c = S.cfg = await api().GetConfig();
  if (!S.cities.length) {
    S.cities = await api().Cities(); S.methods = await api().Methods();
    fillCountries(); S.methods.forEach(m => $('#s-method').add(new Option(m.name, m.id)));
    for (const r of await api().Reciters()) $('#s-reciter').add(new Option(r.name, r.id));
    const dl = $('#tzlist'); [...new Set(S.cities.map(x => x.timezone))].forEach(z => dl.append(new Option(z)));
    const adj = $('#s-adj'); [['fajr', 'الفجر'], ['dhuhr', 'الظهر'], ['asr', 'العصر'], ['maghrib', 'المغرب'], ['isha', 'العشاء']].forEach(([k, n]) => {
      const l = el('label', '', `تعديل ${n} (دقائق)`); const i = el('input'); i.type = 'number'; i.id = 's-adj-' + k; i.dir = 'ltr'; i.style.width = '90px'; l.append(i); adj.append(l);
    });
  }
  const known = S.cities.some(x => x.country === c.country && x.name === c.city);
  $('#s-country').value = known ? c.country : OTHER; $('#s-city').disabled = !known;
  if (known) fillCities(c.country, c.city);
  $('#s-lat').value = c.lat; $('#s-lon').value = c.lon; $('#s-tz').value = c.timezone || ''; $('#s-cityname').value = c.city;
  $('#s-method').value = c.method || 'mwl'; syncAngles();
  if (c.method === 'custom') { $('#s-fajr').value = c.fajrAngle; $('#s-isha').value = c.ishaAngle; }
  $('#s-hanafi').checked = !!c.hanafi; $('#s-hoff').value = c.hijriOffset || 0;
  $('#s-pre').value = String(c.preReminderMin ?? 10); $('#s-kahf').checked = !!c.fridayKahf; $('#s-fast').checked = !!c.fastingReminder; $('#s-ayah').checked = !!c.dailyAyah;
  $('#s-hmethod').value = c.hijriMethod || 'umalqura'; $('#s-adhkar').checked = !!c.adhkarReminders; $('#s-ramrem').checked = !!c.ramadanReminders; $('#s-imsak').value = c.imsakMinutes ?? 10;
  $('#s-lang').value = c.lang || 'ar'; $('#sy-dir').value = await api().SyncDir(); $('#s-autostart').checked = await api().Autostart();
  $('#s-adhan').checked = c.adhanEnabled; $('#s-notify').checked = c.notify; $('#s-src').value = c.adhanSource || ''; $('#s-srcf').value = c.adhanFajrSource || ''; $('#s-vol').value = c.adhanVolume || 80;
  $('#s-reciter').value = await api().CurrentReciter(S.riw); $('#s-theme').value = c.theme; $('#s-fs').value = c.fontSize;
  ['fajr', 'dhuhr', 'asr', 'maghrib', 'isha'].forEach(k => $('#s-adj-' + k).value = (c.adjust || {})[k] || 0);
  const fb = $('#s-fonts'); fb.textContent = '';
  for (const r of await api().Riwayat()) {
    const wrap = el('div', 'fontrow'); wrap.append(el('b', '', r.name));
    const pick = el('button', '', r.font ? 'تغيير الخط' : 'اختيار ملف الخط');
    pick.onclick = async () => { const p = await guard(api().ChooseFont(r.id)); if (p && p !== true) { toast('تم حفظ الخط'); S.cfg = await api().GetConfig(); if (S.riw === r.id) applyRiwaya(); loadSettings(); } };
    wrap.append(pick);
    if (r.font) { const clr = el('button', '', 'إزالة'); clr.onclick = async () => { await api().ClearFont(r.id); S.cfg = await api().GetConfig(); if (S.riw === r.id) applyRiwaya(); loadSettings(); }; wrap.append(clr); }
    fb.append(wrap);
  }
}
$('#s-save').onclick = async () => {
  const c = { ...S.cfg };
  const lat = +$('#s-lat').value, lon = +$('#s-lon').value;
  if (!(lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180)) return $('#s-msg').textContent = 'الإحداثيات غير صحيحة';
  const tz = $('#s-tz').value.trim();
  if (tz) { try { new Intl.DateTimeFormat('en', { timeZone: tz }); } catch { return $('#s-msg').textContent = 'المنطقة الزمنية غير معروفة، مثال: Europe/London'; } }
  const country = $('#s-country').value;
  Object.assign(c, {
    country: country === OTHER ? 'أخرى' : country, city: $('#s-cityname').value.trim() || 'موقعي', lat, lon, timezone: tz,
    method: $('#s-method').value, hanafi: $('#s-hanafi').checked, hijriOffset: +$('#s-hoff').value || 0,
    adhanEnabled: $('#s-adhan').checked, notify: $('#s-notify').checked, adhanSource: $('#s-src').value.trim(), adhanFajrSource: $('#s-srcf').value.trim(), adhanVolume: +$('#s-vol').value || 80,
    hijriMethod: $('#s-hmethod').value, adhkarReminders: $('#s-adhkar').checked, ramadanReminders: $('#s-ramrem').checked, imsakMinutes: +$('#s-imsak').value || 0, lang: $('#s-lang').value,
    preReminderMin: +$('#s-pre').value, fridayKahf: $('#s-kahf').checked, fastingReminder: $('#s-fast').checked, dailyAyah: $('#s-ayah').checked,
    theme: $('#s-theme').value, fontSize: +$('#s-fs').value || 30,
  });
  if (c.method === 'custom') { c.fajrAngle = +$('#s-fajr').value || 18; c.ishaAngle = +$('#s-isha').value || 17; }
  c.adjust = {}; ['fajr', 'dhuhr', 'asr', 'maghrib', 'isha'].forEach(k => { const v = +$('#s-adj-' + k).value; if (v) c.adjust[k] = v; });
  if (await guard(api().SaveConfig(c), $('#s-msg')) !== null) { S.cfg = c; applyReading(); setLang(c.lang); $('#s-msg').textContent = 'تم الحفظ'; S.day = null; S.cal = null; }
};
const adhanCfg = () => ({ ...S.cfg, adhanSource: $('#s-src').value.trim(), adhanFajrSource: $('#s-srcf').value.trim(), adhanVolume: +$('#s-vol').value || 80, notify: $('#s-notify').checked });
async function testAdhan(kind) { S.cfg = adhanCfg(); await api().SaveConfig(S.cfg); api().TestAdhan(kind); }
$('#s-reciter').onchange = async e => { if (await guard(api().SetReciter(e.target.value)) !== null) S.cfg = await api().GetConfig(); };
$('#s-test').onclick = () => testAdhan('main');
$('#s-testf').onclick = () => testAdhan('fajr');
async function pick(kind, input) { const p = await guard(api().ChooseAdhan(kind), $('#s-msg')); if (p) { $(input).value = p; S.cfg = await api().GetConfig(); toast('تم حفظ ملف الأذان'); } }
$('#s-pick').onclick = () => pick('main', '#s-src');
$('#s-pickf').onclick = () => pick('fajr', '#s-srcf');
$('#s-dl').onclick = async () => {
  const u = $('#s-url').value.trim(); if (!u) return toast('اكتب رابط ملف الأذان');
  $('#s-msg').textContent = 'جاري التحميل…';
  const p = await guard(api().DownloadAdhan('main', u), $('#s-msg'));
  if (p) { $('#s-src').value = p; S.cfg = await api().GetConfig(); $('#s-msg').textContent = 'تم تحميل الأذان'; }
};
$('#s-teststop').onclick = () => api().StopAdhan();

/* ---------- Wird & tasbih ---------- */
const DHIKR = ['سبحان الله', 'الحمد لله', 'الله أكبر', 'لا إله إلا الله', 'أستغفر الله', 'اللهم صلِّ على محمد'];
let W = null, TS = {};
function renderWird(w) {
  W = w;
  $('#w-today').textContent = AR(w.today); $('#w-goal').textContent = AR(w.goal); $('#w-streak').textContent = AR(w.streak);
  $('#w-read').textContent = AR(w.read); $('#w-khatmas').textContent = AR(w.khatmas);
  $('#w-bar').style.width = (w.read / w.total * 100) + '%';
  $('#w-hint').textContent = w.today >= w.goal ? 'أتممت وردك اليوم، تقبّل الله منك.' : `باقي ${AR(w.goal - w.today)} صفحة على وردك اليوم. وبهذا المعدل تنتهي الختمة خلال ${AR(w.daysToFinish)} يومًا.`;
}
async function loadWird() {
  renderWird(await api().Wird());
  if (!$('#t-name').options.length) { DHIKR.forEach(d => $('#t-name').add(new Option(d, d))); TS = (await api().GetTasbih()) || {}; }
  showTasbih();
}
function showTasbih() {
  const k = $('#t-name').value, t = +$('#t-target').value || 0;
  $('#t-count').textContent = AR(TS[k] || 0); $('#t-of').textContent = t ? `الهدف ${AR(t)}` : '';
}
$('#t-name').onchange = showTasbih; $('#t-target').oninput = showTasbih;
$('#t-btn').onclick = () => {
  const k = $('#t-name').value, t = +$('#t-target').value || 0; TS[k] = (TS[k] || 0) + 1;
  api().SetTasbih(k, TS[k]); showTasbih();
  if (t && TS[k] % t === 0) toast(`ما شاء الله، أتممت ${AR(t)}`);
};
$('#t-reset').onclick = () => { const k = $('#t-name').value; TS[k] = 0; api().SetTasbih(k, 0); showTasbih(); };
$('#w-setdays').onclick = async () => renderWird(await api().SetKhatmaDays(+$('#w-days').value || 30));
$('#w-mark').onclick = async () => {
  const f = +$('#w-from').value, t = +$('#w-to').value || f; if (!f) return toast('اكتب رقم الصفحة');
  renderWird(await api().MarkPages(f, t)); toast('تم التسجيل');
};
$('#w-continue').onclick = () => { $$('.tab')[0].click(); openPage(W ? W.nextPage : 1); };

/* sleep timer, export */
$('#sl-go').onclick = async () => { await api().SleepTimer(+$('#sl-min').value); toast('سيتوقف الصوت بعد المدة المحددة'); };
$('#sl-off').onclick = async () => { await api().SleepTimer(0); toast('تم إلغاء المؤقّت'); };
$('#x-month').value = new Date().toISOString().slice(0, 7);
$('#x-go').onclick = async () => {
  const [y, m] = $('#x-month').value.split('-').map(Number); if (!y) return;
  const p = await guard(api().ExportMonth(y, m)); if (p && p !== true) toast('تم حفظ الجدول');
};

/* keyboard shortcuts */
document.addEventListener('keydown', e => {
  const tag = document.activeElement ? document.activeElement.tagName : '';
  const typing = /INPUT|SELECT|TEXTAREA/.test(tag);
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f') { e.preventDefault(); $$('.tab')[0].click(); $('#q').focus(); return; }
  if ((e.ctrlKey || e.metaKey) && /^[1-9]$/.test(e.key)) { e.preventDefault(); const t = $$('.tab')[+e.key - 1]; if (t) t.click(); return; }
  if (e.key === 'Escape') {
    if (document.body.classList.contains('focus')) { $('#focus').click(); return; }
    if (!$('#sheet').hidden) { closeSheet(); return; }
    $('#fmt-pop').hidden = $('#waqf-pop').hidden = true;
  }
  if (typing) return;
  if ($('#quran').classList.contains('on')) {
    if (e.key === 'ArrowLeft') $('#next').click();
    else if (e.key === 'ArrowRight') $('#prev').click();
    else if (e.key === '+' || e.key === '=') setFont(S.cfg.fontSize + 2);
    else if (e.key === '-') setFont(S.cfg.fontSize - 2);
    else if (e.key.toLowerCase() === 'f') $('#focus').click();
    else if (e.key === 'Escape') { $('#actions').hidden = true; $$('.ay.sel').forEach(x => x.classList.remove('sel')); S.sel = null; }
  }
  if ($('#wird').classList.contains('on') && e.key === ' ') { e.preventDefault(); $('#t-btn').click(); }
});

/* ---------- settings: location, backup, sync, autostart ---------- */
$('#s-locate').onclick = async () => {
  $('#s-msg').textContent = 'جاري تحديد الموقع…';
  const r = await guard(api().DetectLocation(), $('#s-msg')); if (!r || r === true) return;
  $('#s-country').value = '__other__'; $('#s-city').disabled = true;
  $('#s-lat').value = r.lat; $('#s-lon').value = r.lon; $('#s-tz').value = r.timezone; $('#s-cityname').value = r.city || r.country; $('#s-method').value = r.method; syncAngles();
  $('#s-msg').textContent = `${r.city || ''} ${r.country || ''}: راجع البيانات ثم اضغط «حفظ الإعدادات»`;
};
$('#s-autostart').onchange = async e => { if (await guard(api().SetAutostart(e.target.checked), $('#s-msg')) === null) e.target.checked = !e.target.checked; };
$('#bk-export').onclick = async () => { const p = await guard(api().ExportBackup(), $('#s-msg')); if (p && p !== true) toast('تم حفظ النسخة الاحتياطية'); };
$('#bk-import').onclick = async () => {
  const m = await guard(api().ImportBackup(), $('#s-msg')); if (!m || m === true) return;
  toast(m); S.cfg = await api().GetConfig(); setLang(S.cfg.lang); applyReading(); setLang(S.cfg.lang); initQuran(); loadSettings();
};
$('#sy-pick').onclick = async () => { const d = await guard(api().ChooseSyncDir(), $('#s-msg')); if (d && d !== true) { $('#sy-dir').value = d; toast('تم اختيار المجلد'); } };
$('#sy-now').onclick = async () => { $('#s-msg').textContent = 'جاري المزامنة…'; const m = await guard(api().SyncNow(), $('#s-msg')); if (m && m !== true) { $('#s-msg').textContent = m; refreshFlags(); } };
$('#sy-clear').onclick = async () => { await api().ClearSyncDir(); $('#sy-dir').value = ''; toast('أُوقفت المزامنة'); };

/* ---------- boot ---------- */
window.addEventListener('load', async () => {
  const wait = () => window.go && window.go.main ? Promise.resolve() : new Promise(r => setTimeout(r, 80)).then(wait);
  await wait();
  S.cfg = await api().GetConfig(); applyReading();
  initQuran();
});
