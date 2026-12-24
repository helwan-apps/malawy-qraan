'use strict';
/* Self-check, first-run guide, and the quick-jump palette (Ctrl+K). */
(function () {
  const btn = (t, c, f) => { const b = el('button', c || '', t); b.onclick = f; return b; };

  /* ---------- self-check ---------- */
  function drawDiag(items, append) {
    const ul = $('#dg-list'); if (!append) ul.textContent = '';
    for (const d of items) {
      const li = el('li', d.ok ? 'ok' : 'bad');
      li.append(el('b', '', (d.ok ? '✓ ' : '✗ ') + d.name));
      if (d.detail) li.append(el('small', 'muted', ' ' + d.detail));
      if (!d.ok && d.fix) li.append(el('div', 'fix', d.fix));
      ul.append(li);
    }
  }
  async function runDiag() { drawDiag(await api().Diagnostics()); }
  $('#dg-run').onclick = runDiag;
  $('#dg-net').onclick = async () => { $('#dg-net').disabled = true; drawDiag(await api().NetworkCheck(), true); $('#dg-net').disabled = false; };
  $('#dg-copy').onclick = async () => {
    const t = await api().DiagnosticsReport();
    try { await navigator.clipboard.writeText(t); toast('نُسخ تقرير المشكلة'); } catch (e) { $('#dg-list').textContent = ''; const pre = el('pre', 'report', t); pre.setAttribute('data-noi18n', ''); $('#dg-list').append(pre); toast('انسخ التقرير من هنا'); }
  };
  $('#dg-wiz').onclick = () => startWizard(0);

  /* ---------- first-run guide ---------- */
  const steps = [];
  function startWizard(i) { $('#wiz').hidden = false; showStep(i); }
  function closeWizard(done) { $('#wiz').hidden = true; if (done) { S.cfg.setupDone = true; api().SaveConfig(S.cfg); } }
  function showStep(i) {
    const card = $('#wiz-card'); card.textContent = '';
    const total = steps.length;
    card.append(el('div', 'muted', `${AR(i + 1)} / ${AR(total)}`));
    const body = el('div'); card.append(body);
    steps[i].render(body);
    const nav = el('div', 'row');
    if (i > 0) nav.append(btn('السابق', '', () => showStep(i - 1)));
    nav.append(btn(i + 1 < total ? 'التالي' : 'إنهاء', 'primary', () => i + 1 < total ? showStep(i + 1) : closeWizard(true)));
    if (i + 1 < total) nav.append(btn('تخطَّ الدليل', '', () => closeWizard(true)));
    card.append(nav);
  }
  steps.push({ render(b) {
    b.append(el('h2', '', 'أهلًا بك في ملاوي قرآن'), el('p', '', 'هذا دليل سريع من ٥ خطوات لضبط البرنامج. يمكنك تخطّيه وإعادته من الإعدادات في أي وقت.'));
    const sel = el('select'); sel.add(new Option('العربية', 'ar')); sel.add(new Option('English', 'en')); sel.value = S.cfg.lang || 'ar';
    sel.onchange = async () => { S.cfg.lang = sel.value; await api().SaveConfig(S.cfg); setLang(sel.value); };
    b.append(el('label', '', 'لغة الواجهة '), sel);
  } });
  steps.push({ render(b) {
    b.append(el('h2', '', 'موقعك'), el('p', 'muted', 'المواقيت والقبلة تُحسب من موقعك. اختر مدينتك أو دع البرنامج يحدّدها (يُرسل عنوان IP لخدمة عامة عند الضغط فقط).'));
    const now = el('p', 'big', `${S.cfg.city} · ${S.cfg.timezone}`); b.append(now);
    const msg = el('p', 'msg');
    b.append(btn('حدّد موقعي تلقائيًا', 'primary', async () => {
      msg.textContent = 'جاري تحديد الموقع…';
      const r = await guard(api().DetectLocation(), msg); if (!r || r === true) return;
      Object.assign(S.cfg, { city: r.city || r.country, country: 'أخرى', lat: r.lat, lon: r.lon, timezone: r.timezone, method: r.method });
      await api().SaveConfig(S.cfg); now.textContent = `${S.cfg.city} · ${S.cfg.timezone}`; msg.textContent = 'تم. يمكنك تغيير طريقة الحساب من الإعدادات.';
    }));
    const country = el('select'), city = el('select'); let cities = [];
    api().Cities().then(cs => { cities = cs; [...new Set(cs.map(c => c.country))].forEach(c => country.add(new Option(c, c))); fill(); });
    const fill = () => { city.textContent = ''; cities.filter(c => c.country === country.value).forEach(c => city.add(new Option(c.name, c.name))); };
    country.onchange = fill;
    const pick = btn('استخدم هذه المدينة', '', async () => {
      const c = cities.find(x => x.country === country.value && x.name === city.value); if (!c) return;
      Object.assign(S.cfg, { city: c.name, country: c.country, lat: c.lat, lon: c.lon, timezone: c.timezone, method: c.method });
      await api().SaveConfig(S.cfg); now.textContent = `${c.name} · ${c.timezone}`; msg.textContent = 'تم.';
    });
    b.append(el('div', 'row'), msg); b.lastChild.previousSibling.append(country, city, pick);
  } });
  steps.push({ render(b) {
    b.append(el('h2', '', 'نص المصحف'));
    const msg = el('p', 'msg'); b.append(msg);
    api().QuranReady().then(ok => {
      if (ok) { msg.textContent = '✓ المصحف محمّل.'; return; }
      msg.textContent = 'لم يُحمَّل بعد (يحتاج إنترنت مرة واحدة).';
      b.append(btn('تحميل المصحف', 'primary', async e => { e.target.disabled = true; msg.textContent = 'جاري التحميل…'; const r = await guard(api().DownloadQuran(), msg); e.target.disabled = false; if (r !== null) { msg.textContent = '✓ تم التحميل.'; initQuran(); } }));
    });
  } });
  steps.push({ render(b) {
    b.append(el('h2', '', 'الأذان'), el('p', 'muted', 'اختر ملف صوت الأذان (تسجيل مرخّص للاستخدام الشخصي). بدونه يصلك إشعار صامت فقط.'));
    const msg = el('p', 'msg'); const st = async () => { const s2 = await api().AdhanStatus(); msg.textContent = s2.ready ? '✓ تم اختيار ملف الأذان.' : 'لم تختر ملفًا بعد.'; }; st();
    b.append(btn('اختيار ملف الأذان', 'primary', async () => { const p = await guard(api().ChooseAdhan('main'), msg); if (p) st(); }), msg);
    const chk = el('input'); chk.type = 'checkbox'; api().Autostart().then(v => chk.checked = v);
    chk.onchange = () => guard(api().SetAutostart(chk.checked), msg);
    const l = el('label', 'chk'); l.append(chk, ' تشغيل الأذان والأيقونة مع بداية الجلسة'); b.append(el('div', 'row'));
    b.lastChild.append(l);
  } });
  steps.push({ render(b) {
    b.append(el('h2', '', 'جاهز'), el('p', '', 'نصائح سريعة:'));
    const ul = el('ul');
    ['Ctrl+K: انتقال سريع إلى أي سورة أو آية أو صفحة أو أمر.', 'اضغط على أي آية لتظهر أزرارها: استماع، تكرار، إشارة، ملاحظة، تفسير، حفظ.', 'من الإعدادات: «افحص النظام» يخبرك بما ينقص ويقول كيف تصلحه.', 'بياناتك كلها في مجلد واحد، ويمكن أخذ نسخة احتياطية أو مزامنتها.']
      .forEach(t => ul.append(el('li', '', t)));
    b.append(ul);
  } });
  window.startWizard = startWizard;
  window.addEventListener('load', () => setTimeout(() => { if (S.cfg && !S.cfg.setupDone) startWizard(0); }, 900));

  /* ---------- quick-jump palette ---------- */
  const norm = s => String(s).toLowerCase().replace(/[\u064B-\u065F\u0670]/g, '').replace(/[أإآٱ]/g, 'ا').replace(/ى/g, 'ي').replace(/ة/g, 'ه').replace(/[٠-٩]/g, d => '٠١٢٣٤٥٦٧٨٩'.indexOf(d));
  let results = [], sel = 0;
  function items() {
    const out = [];
    $$('.tab').forEach(t => out.push({ label: t.textContent.trim(), hint: 'تبويب', run: () => t.click() }));
    const act = (label, run) => out.push({ label, hint: 'أمر', run });
    act('تبديل وضع التركيز', () => { $('.tab[data-tab="quran"]').click(); $('#focus').click(); });
    act('ابدأ المراجعة الذكية', () => goHifz('review'));
    act('ورد الحفظ اليوم', () => goHifz('today'));
    act('اختبر نفسي', () => goHifz('quiz'));
    act('إحصائيات الحفظ', () => goHifz('stats'));
    act('الفحص الذاتي للنظام', () => { $('.tab[data-tab="settings"]').click(); setTimeout(() => $('#dg-run').click(), 200); });
    act('دليل الإعداد', () => startWizard(0));
    (S.surahs || []).forEach(s => out.push({ label: `${s.number}. ${s.name.replace(/^سورة\s*/, '')}  ${s.englishName}`, hint: 'سورة', run: () => openAt(S.riw, s.number, 1) }));
    return out;
  }
  function render() {
    const ul = $('#pal-list'); ul.textContent = '';
    results.forEach((r, i) => { const li = el('li', i === sel ? 'on' : ''); li.append(el('span', 'grow', r.label), el('small', 'muted', r.hint)); li.onclick = () => run(r); ul.append(li); });
  }
  function search(q) {
    const t = q.trim(), n = norm(t); let out = [];
    let m;
    if ((m = t.match(/^(\d{1,3})\s*[:\/]\s*(\d{1,3})$/))) out.push({ label: `الآية ${+m[1]}:${+m[2]}`, hint: 'آية', run: () => openAt(S.riw, Math.min(114, +m[1]), +m[2]) });
    else if (/^\d+$/.test(n)) {
      const v = +n;
      if (v >= 1 && v <= 114) out.push({ label: `سورة رقم ${v}`, hint: 'سورة', run: () => openAt(S.riw, v, 1) });
      if (v >= 1 && v <= 604) out.push({ label: `صفحة ${v}`, hint: 'صفحة', run: () => { $('.tab[data-tab="quran"]').click(); openPage(v); } });
      if (v >= 1 && v <= 30) out.push({ label: `الجزء ${v}`, hint: 'جزء', run: async () => { const st = ((await api().JuzStartsOf(S.riw)) || [])[v - 1]; if (st) openAt(S.riw, st.surah, st.n); } });
      if (v >= 1 && v <= 60) out.push({ label: `الحزب ${v}`, hint: 'حزب', run: () => { const q4 = S.quarters[(v - 1) * 4]; if (q4) openAt(S.riw, q4.surah, q4.n); } });
    }
    const all = items();
    if (!n) out = out.concat(all.slice(0, 14));
    else out = out.concat(all.filter(x => norm(x.label).includes(n)).slice(0, 12));
    if (t.length > 1) out.push({ label: `ابحث في الآيات عن «${t}»`, hint: 'بحث', run: async () => { $('.tab[data-tab="quran"]').click(); S.found = (await api().Search(t, 'phrase', S.riw)) || []; $('[data-sub="found"]').hidden = false; S.sub = 'found'; renderIndex(); } });
    results = out; sel = 0; render();
  }
  function open() { $('#pal').hidden = false; $('#pal-q').value = ''; search(''); setTimeout(() => $('#pal-q').focus(), 30); }
  function close() { $('#pal').hidden = true; }
  function run(r) { close(); r.run(); }
  $('#pal-q').addEventListener('input', e => search(e.target.value));
  $('#pal-q').addEventListener('keydown', e => {
    if (e.key === 'ArrowDown') { sel = Math.min(results.length - 1, sel + 1); render(); e.preventDefault(); }
    else if (e.key === 'ArrowUp') { sel = Math.max(0, sel - 1); render(); e.preventDefault(); }
    else if (e.key === 'Enter' && results[sel]) run(results[sel]);
    else if (e.key === 'Escape') close();
  });
  $('#pal').addEventListener('click', e => { if (e.target.id === 'pal') close(); });
  document.addEventListener('keydown', e => { if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); $('#pal').hidden ? open() : close(); } });
})();
