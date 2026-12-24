'use strict';
/* Adhkar, Ramadan (imsakiya + fasting tracker), and offline audio downloads. */
(function () {
  const WD = ['الأحد', 'الاثنين', 'الثلاثاء', 'الأربعاء', 'الخميس', 'الجمعة', 'السبت'];
  const btn = (text, cls, fn) => { const b = el('button', cls || '', text); b.onclick = fn; return b; };

  /* ---------- adhkar ---------- */
  let cats = [], alang = 'ar', counts = {};
  const adLang = async () => { const want = LANG === 'en' ? 'en' : 'ar'; return (want === 'en' && !(await api().AdhkarInstalled('en')) && (await api().AdhkarInstalled('ar'))) ? 'ar' : want; };
  const findCat = (ar, en) => cats.find(c => alang === 'en' ? en.some(w => c.name.toLowerCase().includes(w)) : ar.some(w => c.name.includes(w)));

  async function adhkar() {
    alang = await adLang();
    const ok = await api().AdhkarInstalled(alang);
    $('#ad-setup').hidden = ok; $('#ad-main').hidden = !ok;
    if (!ok) return;
    cats = (await api().AdhkarCategories(alang)) || [];
    const morning = cats.find(c => c.id === 1) || cats[0];
    $('#ad-morning').onclick = () => openCat(morning, 'morning');
    $('#ad-evening').onclick = () => openCat(morning, 'evening');
    const after = findCat(['بعد السلام', 'بعد الصلاة'], ['after']), sleep = findCat(['النوم'], ['sleep']);
    $('#ad-after').hidden = !after; $('#ad-sleep').hidden = !sleep;
    if (after) $('#ad-after').onclick = () => openCat(after);
    if (sleep) $('#ad-sleep').onclick = () => openCat(sleep);
    drawList(''); todayStatus();
  }
  async function todayStatus() {
    const d = await api().AdhkarDone();
    $('#ad-today').textContent = `أذكار الصباح: ${d.morning ? '✓' : '—'} · أذكار المساء: ${d.evening ? '✓' : '—'}`;
  }
  function drawList(q) {
    const ul = $('#ad-list'); ul.textContent = '';
    cats.filter(c => !q || c.name.toLowerCase().includes(q.toLowerCase())).forEach(c => {
      const li = el('li'); li.append(el('span', 'grow', c.name), el('small', 'muted', AR(c.count)));
      li.onclick = () => openCat(c); ul.append(li);
    });
  }
  $('#ad-q').oninput = e => drawList(e.target.value.trim());
  $('#ad-dl').onclick = async () => {
    $('#ad-dl').disabled = true; $('#ad-msg').textContent = '…';
    const l = LANG === 'en' ? 'en' : 'ar';
    const r = await guard(api().AdhkarDownload(l), $('#ad-msg'));
    $('#ad-dl').disabled = false; if (r !== null) adhkar();
  };
  async function openCat(cat, markKind) {
    const items = (await api().AdhkarItems(alang, cat.id)) || [];
    const view = $('#ad-view'); view.textContent = '';
    view.append(el('h3', '', cat.name));
    const done = new Set(); const status = el('p', 'muted');
    const upd = () => { status.textContent = `${AR(done.size)} / ${AR(items.length)}`; };
    items.forEach((it, i) => {
      const box = el('div', 'dhikr'); const txt = el('p', 'dtext', it.text); txt.dir = alang === 'ar' ? 'rtl' : 'auto';
      const key = cat.id + ':' + it.id; let n = counts[key] || 0;
      const c = el('button', 'dcount', ''); const paint = () => { c.textContent = `${AR(n)} / ${AR(it.count)}`; c.classList.toggle('full', n >= it.count); if (n >= it.count) done.add(i); else done.delete(i); upd(); };
      c.onclick = () => { if (n < it.count) n++; counts[key] = n; paint(); };
      const reset = btn('↺', '', () => { n = 0; counts[key] = 0; paint(); });
      const row = el('div', 'row'); row.append(c, reset);
      if (it.audio) row.append(btn('استمع', '', () => guard(api().PlayURL(cat.name, it.audio))));
      box.append(txt, row); view.append(box); paint();
    });
    view.prepend(status);
    if (markKind) {
      const label = markKind === 'morning' ? 'أتممت أذكار الصباح' : 'أتممت أذكار المساء';
      view.append(btn(label + ' ✓', 'primary', async () => { await api().MarkAdhkar(markKind, true); toast('تقبّل الله منك'); todayStatus(); }));
    }
    view.append(el('p', 'muted', 'المصدر: حصن المسلم (مشروع Islamic-Pro-azkar-API). الأذكار الصباحية والمسائية في مجموعة واحدة.'));
    view.scrollIntoView({ behavior: 'smooth' });
  }

  /* ---------- Ramadan ---------- */
  async function ramadan() {
    if (!$('#rm-year').value) $('#rm-year').value = await api().CurrentHijriYear();
    await imsak(); await fasting();
  }
  async function imsak() {
    const y = +$('#rm-year').value;
    const im = await guard(api().Imsakiya(y), $('#rm-info')); if (!im || im === true) return;
    $('#rm-info').textContent = `رمضان ${AR(y)} هـ يبدأ ${AR(im.start)} ويمتد ${AR(im.days)} يومًا`;
    const t = $('#rm-tbl'); t.textContent = '';
    const head = el('tr'); ['رقم اليوم', 'التاريخ', '', 'الإمساك', 'الفجر', 'الشروق', 'الظهر', 'العصر', 'المغرب', 'العشاء'].forEach(h => head.append(el('th', '', h))); t.append(head);
    const today = new Date().toISOString().slice(0, 10);
    im.rows.forEach(r => {
      const tr = el('tr', r.date === today ? 'todayrow' : '');
      [AR(r.day), AR(r.date), WD[r.weekday], r.imsak, r.fajr, r.sunrise, r.dhuhr, r.asr, r.maghrib, r.isha].forEach((x, k) => tr.append(el('td', k > 2 ? 'num' : '', k > 2 ? AR(x) : x)));
      t.append(tr);
    });
  }
  $('#rm-go').onclick = imsak;
  $('#rm-export').onclick = async () => { const p = await guard(api().ExportImsakiya(+$('#rm-year').value)); if (p && p !== true) toast('تم حفظ الإمساكية'); };
  $('#rm-wird').onclick = async () => { renderWird(await api().SetKhatmaDays(30)); toast('هدفك اليومي الآن لختمة في ٣٠ يومًا (تبويب الورد)'); };
  function drawFast(f) {
    const box = $('#fs-stats'); box.textContent = '';
    const kinds = { ramadan: 'رمضان', qada: 'قضاء', sunnah: 'نافلة' };
    [[AR(f.owed), 'أيام عليّ قضاؤها'], [`${AR(f.ramadanFasted)} / ${AR(f.ramadanDays)}`, `صيام رمضان ${AR(f.ramadanYear)}`], [f.today ? kinds[f.today] : '—', 'صيام اليوم']]
      .forEach(([v, l]) => { const d = el('div', 'stat'); d.append(el('b', '', v), el('span', '', l)); box.append(d); });
    const ul = $('#fs-recent'); ul.textContent = '';
    (f.recent || []).slice(0, 10).forEach(r => ul.append(el('li', '', `${AR(r.date)} — ${kinds[r.kind] || r.kind}`)));
  }
  async function fasting() { drawFast(await api().FastingStatus()); }
  const log = async kind => drawFast(await api().LogFast('', kind));
  $('#fs-ramadan').onclick = () => log('ramadan'); $('#fs-qada').onclick = () => log('qada');
  $('#fs-sunnah').onclick = () => log('sunnah'); $('#fs-clear').onclick = () => log('');
  $('#fs-add').onclick = async () => drawFast(await api().AddOwedFasts(+$('#fs-owed-n').value || 1));
  $('#fs-sub').onclick = async () => drawFast(await api().AddOwedFasts(-(+$('#fs-owed-n').value || 1)));

  /* ---------- offline audio ---------- */
  const fmtMB = b => (b / 1048576).toFixed(b > 10485760 ? 0 : 1);
  async function audioInfo() {
    const i = await api().AudioCacheInfo();
    $('#dl-info').textContent = i.files ? `المنزَّل: ${AR(i.files)} ملفًا (${AR(fmtMB(i.bytes))} ميغابايت)` : 'لم تُنزَّل تلاوات بعد.';
  }
  function radioInit() {
    const f = $('#dl-from'), t = $('#dl-to');
    if (!f.options.length && S.surahs.length) S.surahs.forEach(s => { const l = `${AR(s.number)}. ${s.name.replace(/^سورة\s*/, '')}`; f.add(new Option(l, s.number)); t.add(new Option(l, s.number)); t.value = 114; });
    audioInfo();
  }
  $('#dl-go').onclick = async () => {
    $('#dl-msg').textContent = '';
    if (await guard(api().DownloadAudio(S.riw, +$('#dl-from').value, +$('#dl-to').value), $('#dl-msg')) !== null) $('#dl-msg').textContent = 'بدأ التنزيل…';
  };
  $('#dl-cancel').onclick = () => api().CancelAudioDownload();
  let armed = null;
  $('#dl-clear').onclick = async e => {
    if (!armed) { e.target.textContent = 'اضغط مرة أخرى للتأكيد'; armed = setTimeout(() => { armed = null; e.target.textContent = 'حذف التلاوات المنزّلة'; }, 4000); return; }
    clearTimeout(armed); armed = null; e.target.textContent = 'حذف التلاوات المنزّلة';
    await api().ClearAudioCache(''); audioInfo(); toast('حُذفت التلاوات المنزّلة');
  };
  if (window.runtime && runtime.EventsOn) runtime.EventsOn('audioprogress', p => {
    $('#dl-bar').style.width = (p.total ? p.done * 100 / p.total : 0) + '%';
    $('#dl-msg').textContent = p.finished ? (p.cancelled ? 'أُلغي التنزيل' : `اكتمل التنزيل${p.failed ? ` (تعذّر ${AR(p.failed)} ملفًا)` : ''}`) : `${AR(p.done)} / ${AR(p.total)}`;
    if (p.finished) audioInfo();
  });

  window.Extras = { adhkar, ramadan, radioInit };
})();
