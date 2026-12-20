'use strict';
const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const api = () => window.go.main.App;
const AR = n => String(n).replace(/\d/g, d => '٠١٢٣٤٥٦٧٨٩'[d]);
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const S = { cfg: null, surahs: [], cur: { surah: 1, ayah: 1 }, mode: 'surah', page: 1, sel: null, marks: [], day: null, cal: null, cities: [], methods: [], sub: 'surahs', found: [] };

function toast(msg) { const t = $('#toast'); t.textContent = msg; t.hidden = false; clearTimeout(toast.h); toast.h = setTimeout(() => t.hidden = true, 2600); }
async function guard(p, msgEl) { try { const v = await p; return v === null ? true : v; } catch (e) { const m = String(e && e.message || e); if (msgEl) msgEl.textContent = m; else toast(m); return null; } }

/* ---------- tabs ---------- */
$$('.tab').forEach(b => b.onclick = () => {
  $$('.tab').forEach(x => x.classList.toggle('on', x === b));
  $$('.pane').forEach(p => p.classList.toggle('on', p.id === b.dataset.tab));
  ({ wird: loadWird, prayer: loadPrayer, calendar: () => S.cal || calToday(), radio: loadRadio, settings: loadSettings })[b.dataset.tab]?.();
});

/* ---------- Quran ---------- */
const typeAr = t => t === 'Meccan' ? 'مكية' : 'مدنية';
const surahName = n => (S.surahs[n - 1]?.name || '').replace(/^سورة\s*/, '');

async function initQuran() {
  if (!(await api().QuranReady())) { $('#setup').hidden = false; $('#reader').hidden = true; $('#index').hidden = true; return; }
  $('#setup').hidden = true; $('#reader').hidden = false; $('#index').hidden = false;
  S.surahs = await api().Surahs();
  S.marks = await api().Bookmarks();
  const last = await api().LastRead();
  renderIndex();
  openSurah(last.surah, last.ayah);
}
$('#dl').onclick = async () => {
  $('#dl').disabled = true; $('#dlmsg').textContent = 'جاري التحميل…';
  const r = await guard(api().DownloadQuran(), $('#dlmsg'));
  $('#dl').disabled = false;
  if (r !== null) initQuran();
};

function render(ayahs, focus) {
  const box = $('#text'); box.textContent = '';
  const leaf = el('div', 'leaf'); box.append(leaf);
  let p = null;
  for (const a of ayahs) {
    if (a.n === 1) {
      const info = S.surahs[a.surah - 1];
      const h = el('div', 'sura'); h.append(el('b', '', info.name));
      h.append(el('small', '', `${typeAr(info.type)} · ${AR(info.count)} آية`));
      leaf.append(h);
      if (a.surah !== 1 && a.surah !== 9) leaf.append(el('div', 'basmala', 'بِسْمِ ٱللَّهِ ٱلرَّحْمَٰنِ ٱلرَّحِيمِ'));
      p = el('p'); p.style.margin = '0'; leaf.append(p);
    }
    if (!p) { p = el('p'); p.style.margin = '0'; leaf.append(p); }
    const s = el('span', 'ay'); s.dataset.s = a.surah; s.dataset.n = a.n;
    s.dataset.p = a.page;
    s.append(document.createTextNode(a.text + ' '));
    if (a.sajda) s.append(el('span', 'sajda', '۩ '));
    s.append(el('i', 'no', AR(a.n)));
    s.append(document.createTextNode(' '));
    p.append(s);
  }
  $('#title').textContent = S.mode === 'page'
    ? `صفحة ${AR(S.page)} · الجزء ${AR(ayahs[0]?.juz || '')}`
    : `${surahName(S.cur.surah)} · الجزء ${AR(ayahs[0]?.juz || '')}`;
  S.view = ayahs[0]?.page || 1;
  $('#mode').textContent = S.mode === 'page' ? 'عرض السورة' : 'عرض الصفحة';
  if (focus) { const t = $(`.ay[data-s="${focus.surah}"][data-n="${focus.ayah}"]`); if (t) { select(t); t.scrollIntoView({ block: 'center' }); } }
  else box.scrollTop = 0;
}
async function openSurah(n, ayah) {
  S.mode = 'surah'; S.cur = { surah: n, ayah: ayah || 1 };
  const list = await api().GetSurah(n);
  render(list, ayah > 1 ? { surah: n, ayah } : null);
  api().SetLastRead(n, ayah || 1);
}
async function openPage(p) {
  S.mode = 'page'; S.page = Math.min(604, Math.max(1, p));
  const list = await api().GetPage(S.page);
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
  api().SetLastRead(S.sel.surah, S.sel.ayah);
  if (!$('#extra').hidden) showExtra();
}
$('#text').addEventListener('click', e => { const t = e.target.closest('.ay'); if (t) select(t); });
$('#prev').onclick = () => S.mode === 'page' ? openPage(S.page - 1) : openSurah(Math.max(1, S.cur.surah - 1));
$('#next').onclick = () => S.mode === 'page' ? openPage(S.page + 1) : openSurah(Math.min(114, S.cur.surah + 1));
$('#mode').onclick = async () => {
  if (S.mode === 'surah') { const a = (await api().GetSurah(S.cur.surah)).find(x => x.n === S.cur.ayah); openPage(a ? a.page : 1); }
  else openSurah(S.cur.surah, S.cur.ayah);
};
function setFont(px) { px = Math.max(18, Math.min(72, px)); document.documentElement.style.setProperty('--fs', px + 'px'); S.cfg.fontSize = px; api().SaveConfig(S.cfg); }
$('#fsm').onclick = () => setFont(S.cfg.fontSize - 2);
$('#fsp').onclick = () => setFont(S.cfg.fontSize + 2);
$('#a-play').onclick = () => S.sel && guard(api().PlayRecitation(S.sel.surah, S.sel.ayah, S.sel.ayah));
$('#a-from').onclick = () => S.sel && guard(api().PlayRecitation(S.sel.surah, S.sel.ayah, 0));
$('#a-stop').onclick = () => api().StopAudio();
$('#a-rep').onclick = () => S.sel && guard(api().PlayRepeat(S.sel.surah, S.sel.ayah, S.sel.ayah, +$('#a-times').value));
$('#hifz').onclick = () => { const on = $('#text').classList.toggle('hifz'); $('#hifz').textContent = on ? 'إظهار الآيات' : 'وضع الحفظ'; $$('.ay.rev').forEach(x => x.classList.remove('rev')); if (on) toast('اضغط على الآية لإظهارها'); };
$('#b-done').onclick = async () => {
  const n = $('.ay.sel'); const p = n ? +n.dataset.p : S.view;
  renderWird(await api().MarkPages(p, p)); toast(`تم تسجيل صفحة ${AR(p)} في وردك`);
};

/* tafsir and translations */
$('#a-extra').onclick = async () => {
  if (!S.editions) S.editions = await api().Editions();
  const sel = $('#ex-ed'); if (!sel.options.length) S.editions.forEach(e => sel.add(new Option((e.kind === 'tafsir' ? 'تفسير: ' : 'ترجمة: ') + e.name, e.id)));
  $('#extra').hidden = !$('#extra').hidden; if (!$('#extra').hidden) showExtra();
};
$('#ex-ed').onchange = showExtra;
async function showExtra() {
  if (!S.sel) return;
  const id = $('#ex-ed').value, ed = S.editions.find(e => e.id === id), t = $('#ex-text'); t.textContent = '';
  if (!ed.installed) {
    const b = el('button', 'primary', `تحميل «${ed.name}» (مرة واحدة)`);
    b.onclick = async () => { b.disabled = true; b.textContent = 'جاري التحميل…'; if (await guard(api().DownloadEdition(id)) !== null) { S.editions = await api().Editions(); showExtra(); } else { b.disabled = false; b.textContent = 'أعد المحاولة'; } };
    t.append(b); return;
  }
  t.dir = /^(ar|ur)\./.test(id) ? 'rtl' : 'ltr';
  t.textContent = (await api().AyahExtra(id, S.sel.surah, S.sel.ayah)) || 'لا يوجد نص لهذه الآية';
}
$('#a-bm').onclick = async () => {
  if (!S.sel) return;
  const added = await api().ToggleBookmark(S.sel.surah, S.sel.ayah);
  S.marks = await api().Bookmarks(); toast(added ? 'تمت إضافة الإشارة' : 'تم حذف الإشارة');
  if (S.sub === 'marks') renderIndex();
};
$('#a-copy').onclick = () => {
  const n = $('.ay.sel'); if (!n) return;
  const txt = n.textContent.replace(/\s*[٠-٩]+\s*$/, '').trim() + ` (${surahName(S.sel.surah)}: ${AR(S.sel.ayah)})`;
  navigator.clipboard.writeText(txt).then(() => toast('تم النسخ'), () => toast('تعذّر النسخ'));
};

/* index pane */
$$('.sub button').forEach(b => b.onclick = () => { S.sub = b.dataset.sub; renderIndex(); });
async function renderIndex() {
  $$('.sub button').forEach(b => b.classList.toggle('on', b.dataset.sub === S.sub));
  const ul = $('#list'); ul.textContent = '';
  if (S.sub === 'surahs') for (const s of S.surahs) {
    const li = el('li'); li.append(el('span', 'num', AR(s.number)), el('span', 'ar grow', s.name.replace(/^سورة\s*/, '')), el('small', '', `${typeAr(s.type)} · ${AR(s.count)}`));
    li.onclick = () => openSurah(s.number); ul.append(li);
  }
  if (S.sub === 'juz') for (const a of await api().JuzStarts()) {
    const li = el('li'); li.append(el('span', 'ar', `الجزء ${AR(a.juz)}`), el('small', '', `${surahName(a.surah)} : ${AR(a.n)}`));
    li.onclick = () => openSurah(a.surah, a.n); ul.append(li);
  }
  if (S.sub === 'marks') {
    if (!S.marks.length) ul.append(el('li', '', 'لا توجد إشارات بعد. اضغط على آية ثم «إشارة».'));
    for (const m of S.marks) { const li = el('li'); li.append(el('span', 'ar', `${surahName(m.surah)} : ${AR(m.ayah)}`)); li.onclick = () => openSurah(m.surah, m.ayah); ul.append(li); }
  }
  if (S.sub === 'found') {
    if (!S.found.length) ul.append(el('li', '', 'لا نتائج'));
    for (const a of S.found) {
      const li = el('li', 'col'); li.append(el('small', '', `${surahName(a.surah)} : ${AR(a.n)}`), el('span', 'snip', a.text));
      li.onclick = () => openSurah(a.surah, a.n); ul.append(li);
    }
  }
}
$('#q').addEventListener('keydown', async e => {
  if (e.key !== 'Enter') return;
  const raw = e.target.value.trim().replace(/[٠-٩]/g, d => '٠١٢٣٤٥٦٧٨٩'.indexOf(d));
  const m = raw.match(/^(\d{1,3})\s*[:\/]\s*(\d{1,3})$/);
  if (m) return openSurah(Math.min(114, +m[1]), +m[2]);
  if (!raw) return;
  S.found = await api().Search(raw) || [];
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
  rs.value = S.cfg.reciter; refreshNow();
}
async function refreshNow() { $('#now').textContent = (await api().NowPlaying()) || 'لا شيء يعمل'; }
$('#r-stop').onclick = async () => { await api().StopAudio(); refreshNow(); };
$('#r-add').onclick = async () => {
  const name = $('#r-name').value.trim(), url = $('#r-url').value.trim();
  if (!name || !/^https?:\/\//.test(url)) return toast('اكتب الاسم ورابطًا يبدأ بـ http');
  S.cfg.stations.push({ id: 'u' + Date.now(), name, url }); await api().SaveConfig(S.cfg);
  $('#r-name').value = $('#r-url').value = ''; loadRadio();
};
$('#rc-reciter').onchange = async e => { S.cfg.reciter = e.target.value; await api().SaveConfig(S.cfg); };
$('#rc-play').onclick = async () => {
  if (!S.surahs.length) return toast('حمّل المصحف أولًا من تبويب المصحف');
  if (await guard(api().PlayRecitation(+$('#rc-surah').value, +$('#rc-from').value || 1, 0), $('#r-msg')) !== null) { $('#r-msg').textContent = ''; setTimeout(refreshNow, 800); }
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
  $('#s-adhan').checked = c.adhanEnabled; $('#s-notify').checked = c.notify; $('#s-src').value = c.adhanSource || ''; $('#s-srcf').value = c.adhanFajrSource || ''; $('#s-vol').value = c.adhanVolume || 80;
  $('#s-reciter').value = c.reciter; $('#s-theme').value = c.theme; $('#s-fs').value = c.fontSize;
  ['fajr', 'dhuhr', 'asr', 'maghrib', 'isha'].forEach(k => $('#s-adj-' + k).value = (c.adjust || {})[k] || 0);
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
    preReminderMin: +$('#s-pre').value, fridayKahf: $('#s-kahf').checked, fastingReminder: $('#s-fast').checked, dailyAyah: $('#s-ayah').checked,
    reciter: $('#s-reciter').value, theme: $('#s-theme').value, fontSize: +$('#s-fs').value || 30,
  });
  if (c.method === 'custom') { c.fajrAngle = +$('#s-fajr').value || 18; c.ishaAngle = +$('#s-isha').value || 17; }
  c.adjust = {}; ['fajr', 'dhuhr', 'asr', 'maghrib', 'isha'].forEach(k => { const v = +$('#s-adj-' + k).value; if (v) c.adjust[k] = v; });
  if (await guard(api().SaveConfig(c), $('#s-msg')) !== null) { S.cfg = c; applyTheme(); $('#s-msg').textContent = 'تم الحفظ'; S.day = null; }
};
const adhanCfg = () => ({ ...S.cfg, adhanSource: $('#s-src').value.trim(), adhanFajrSource: $('#s-srcf').value.trim(), adhanVolume: +$('#s-vol').value || 80, notify: $('#s-notify').checked });
async function testAdhan(kind) { S.cfg = adhanCfg(); await api().SaveConfig(S.cfg); api().TestAdhan(kind); }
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
function applyTheme() { document.documentElement.dataset.theme = S.cfg.theme || 'night'; document.documentElement.style.setProperty('--fs', (S.cfg.fontSize || 30) + 'px'); }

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
  const typing = /INPUT|SELECT|TEXTAREA/.test(document.activeElement ? document.activeElement.tagName : '');
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f') { e.preventDefault(); $$('.tab')[0].click(); $('#q').focus(); return; }
  if ((e.ctrlKey || e.metaKey) && /^[1-6]$/.test(e.key)) { e.preventDefault(); const t = $$('.tab')[+e.key - 1]; if (t) t.click(); return; }
  if (typing) return;
  if ($('#quran').classList.contains('on')) {
    if (e.key === 'ArrowLeft') $('#next').click();
    else if (e.key === 'ArrowRight') $('#prev').click();
    else if (e.key === '+' || e.key === '=') $('#fsp').click();
    else if (e.key === '-') $('#fsm').click();
    else if (e.key === 'Escape') { $('#actions').hidden = true; $('#extra').hidden = true; $$('.ay.sel').forEach(x => x.classList.remove('sel')); S.sel = null; }
  }
  if ($('#wird').classList.contains('on') && e.key === ' ') { e.preventDefault(); $('#t-btn').click(); }
});

/* ---------- boot ---------- */
window.addEventListener('load', async () => {
  const wait = () => window.go && window.go.main ? Promise.resolve() : new Promise(r => setTimeout(r, 80)).then(wait);
  await wait();
  S.cfg = await api().GetConfig(); applyTheme();
  initQuran();
});
