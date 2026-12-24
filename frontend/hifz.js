'use strict';
/* Memorisation: today's plan, spaced review, recall, quizzes, recording, schedule, statistics, plans. */
(function () {
  const WD = ['الأحد', 'الاثنين', 'الثلاثاء', 'الأربعاء', 'الخميس', 'الجمعة', 'السبت'];
  const GRADES = [['نسيت', 2, 'g-bad'], ['صعب', 3, 'g-hard'], ['جيد', 4, 'g-good'], ['سهل', 5, 'g-easy']];
  let cur = 'today', pending = null;

  const card = (title) => { const c = el('div', 'hcard'); if (title) c.append(el('h3', '', title)); return c; };
  const para = (t, cls) => el('p', cls || '', t);
  const btn = (text, cls, fn) => { const b = el('button', cls || '', text); b.onclick = fn; return b; };
  const row = (...kids) => { const r = el('div', 'row'); r.append(...kids); return r; };
  const bar = pct => { const b = el('div', 'bar-prog'); const i = el('i'); i.style.width = Math.min(100, pct) + '%'; b.append(i); return b; };
  const field = (label, input) => { const l = el('label', '', label); l.append(input); return l; };
  const numInput = (v, min, max, w) => { const i = el('input'); i.type = 'number'; i.min = min; i.max = max; i.value = v; if (w) i.style.width = w; return i; };
  const surahSelect = (v) => { const s = el('select'); S.surahs.forEach(x => s.add(new Option(`${AR(x.number)}. ${x.name.replace(/^سورة\s*/, '')}`, x.number))); s.value = v || 1; return s; };
  const ayahCount = n => (S.surahs[n - 1] || { count: 286 }).count;
  const sname = n => (S.surahs[n - 1]?.name || '').replace(/^سورة\s*/, '');
  const lbl = (s, f, t) => f === t ? `${sname(s)} ${AR(f)}` : `${sname(s)} ${AR(f)}–${AR(t)}`;

  async function ensureQuran(body) {
    if (S.surahs.length) return true;
    S.surahs = (await api().Surahs()) || [];
    if (!S.surahs.length) { body.append(para('حمّل المصحف أولًا من تبويب «المصحف».', 'msg')); return false; }
    return true;
  }
  async function ayahsOf(riw, surah, from, to) { return ((await api().CorpusSurah(riw || S.riw, surah)) || []).filter(a => a.n >= from && a.n <= to); }
  function showAyahs(host, list) {
    host.textContent = '';
    const p = el('p', 'revtext');
    for (const a of list) { const s = el('span', 'ay'); addText(s, a.text + ' '); s.append(el('i', 'no', AR(a.n)), ' '); p.append(s); }
    host.append(p);
  }
  function goRead(riw, surah, ayah) { openAt(riw, surah, ayah); }
  const riwName = () => (S.riwayat.find(r => r.id === S.riw) || { name: '' }).name;

  /* ---------- navigation ---------- */
  function load() { show(cur); }
  function show(sec) {
    cur = sec; $$('#h-nav button').forEach(b => b.classList.toggle('on', b.dataset.h === sec));
    const body = $('#h-body'); body.textContent = '';
    const p = pending; pending = null;
    ensureQuran(body).then(ok => { if (ok) SEC[sec](body, p); });
  }
  $$('#h-nav button').forEach(b => b.onclick = () => show(b.dataset.h));
  window.goHifz = (sec, params) => { cur = sec; pending = params || null; $('.tab[data-tab="hifz"]').click(); };
  window.Hifz = { load };

  /* ---------- recall: hide the text, write it from memory ---------- */
  function recallPanel(host, riw, surah, from, to, onResult) {
    const ta = el('textarea'); ta.rows = 7; ta.dir = 'rtl'; ta.placeholder = 'اكتب ما تحفظه هنا دون النظر في المصحف…';
    const out = el('div', 'recall-out');
    const hintBox = el('div', 'muted');
    const hint = btn('تلميح: أول كلمة', '', async () => { const a = await ayahsOf(riw, surah, from, from); hintBox.textContent = 'أول كلمة: ' + ((a[0]?.text || '').split(/\s+/)[0] || ''); });
    const check = btn('تحقّق', 'primary', async () => {
      const res = await guard(api().GradeRecall(riw, surah, from, to, ta.value));
      if (!res || res === true) return;
      out.textContent = '';
      const line = el('p', 'revtext');
      res.words.forEach(w => { line.append(el('span', w.ok ? 'rok' : 'rmiss', w.t), ' '); });
      out.append(el('p', 'big', `الدقة: ${AR(res.accuracy)}٪`), line);
      if (res.extra && res.extra.length) out.append(el('p', 'muted', 'كلمات زائدة أو خاطئة كتبتها: ' + res.extra.join(' ، ')));
      out.append(el('p', 'muted', 'الأخضر صحيح، والأحمر كلمات نسيتها أو أخطأت فيها.'));
      if (onResult) onResult(res);
    });
    const peek = btn('أظهر الآيات', '', async () => { const d = el('div'); showAyahs(d, await ayahsOf(riw, surah, from, to)); out.textContent = ''; out.append(d); if (onResult) onResult(null); });
    host.append(ta, row(check, hint, peek), hintBox, out);
  }

  /* ---------- sections ---------- */
  const SEC = {};

  SEC.today = async (body) => {
    const [pt, rq] = await Promise.all([api().PlanToday(), api().ReviewQueue(1)]);
    const c = card('ورد الحفظ اليوم'); body.append(c);
    if (!pt.has) {
      c.append(para('لا توجد خطة حفظ بعد. أنشئ خطة تناسب وقتك، وستحدد لك البرنامج كل يوم.'), btn('أنشئ خطة', 'primary', () => show('plans')));
    } else {
      c.append(el('div', 'muted', `${pt.name} · تقدّم الخطة ${AR(pt.progress)}٪`), bar(pt.progress));
      if (pt.finish) c.append(para(`بهذا المعدل تنتهي الخطة تقريبًا في ${AR(pt.finish)}`, 'muted'));
      if (pt.finished) c.append(para('أتممت الخطة كلها، ما شاء الله. راجع محفوظك بانتظام.', 'big'));
      else if (pt.dayOff) c.append(para('اليوم إجازة في خطتك. راجع محفوظك فقط.', 'big'));
      else if (pt.done) c.append(para('أتممت ورد اليوم ✓ تقبّل الله منك.', 'big'));
      else {
        const each = numInput(3, 1, 50, '70px'), whole = numInput(3, 1, 50, '70px');
        c.append(para(`الجديد اليوم: ${AR(pt.ayahs)} آية (${AR(pt.pages)} صفحة تقريبًا)`, 'big'));
        for (const r of pt.chunk || []) {
          c.append(el('div', 'chunk', ''));
          const box = c.lastChild; box.append(el('b', '', r.label));
          box.append(row(
            btn('اقرأ', '', () => goRead(r.riwaya, r.surah, r.from)),
            btn('استمع بالتكرار', '', () => guard(api().PlayHifz(r.riwaya, r.surah, r.from, r.to, +each.value || 1, +whole.value || 1))),
            btn('اختبر نفسي', '', () => goHifz('recall', { riwaya: r.riwaya, surah: r.surah, from: r.from, to: r.to })),
            btn('سجّل صوتي', '', () => goHifz('record', { riwaya: r.riwaya, surah: r.surah, ayah: r.from }))));
        }
        c.append(row(field('تكرار كل آية', each), field('تكرار المقطع', whole)));
        const part = numInput('', 1, 500, '90px'); part.placeholder = 'الكل';
        c.append(row(field('حفظت عددًا من الآيات فقط؟', part), btn('أتممت الحفظ ✓', 'primary', async () => {
          const r = await guard(api().PlanComplete(+part.value || 0)); if (r && r !== true) { toast('تم تسجيل حفظك، وأُضيف للمراجعة غدًا'); show('today'); }
        })));
      }
    }
    const rv = card('المراجعة');
    body.append(rv);
    if (rq.totalDue) rv.append(para(`عندك ${AR(rq.totalDue)} مقطعًا مستحقًا للمراجعة اليوم.`, 'big'), btn('ابدأ المراجعة', 'primary', () => show('review')));
    else rv.append(para(rq.units ? 'لا مراجعة مستحقة اليوم ✓' : 'لم تضف مقاطع للمراجعة بعد. ما تحفظه من خطتك يُضاف تلقائيًا، أو أضف مقاطع من تبويب «مقاطعي».'));
    if (pt.recent && pt.recent.length) {
      rv.append(el('h4', '', 'محفوظ هذا الأسبوع (مراجعة قريبة)'));
      const ch = el('div', 'chips'); pt.recent.forEach(u => ch.append(btn(u.label, 'chip', () => goRead(u.riwaya, u.surah, u.from)))); rv.append(ch);
    }
    if (rq.weak && rq.weak.length) {
      rv.append(el('h4', '', 'آيات تحتاج مراجعة أكثر'));
      const ch = el('div', 'chips'); rq.weak.forEach(w => ch.append(btn(w.label, 'chip weak', () => goRead(w.riwaya, w.surah, w.n)))); rv.append(ch);
    }
  };

  SEC.review = async (body) => {
    const info = await api().ReviewQueue(30); const q = info.due || []; let i = 0, done = 0;
    const host = el('div'); body.append(host);
    const step = () => {
      host.textContent = '';
      if (i >= q.length) {
        const c = card('انتهت مراجعة اليوم'); host.append(c);
        c.append(para(done ? `راجعت ${AR(done)} مقطعًا. بارك الله فيك.` : 'لا توجد مراجعات مستحقة الآن ✓', 'big'));
        if (info.totalDue > q.length) c.append(para(`بقي ${AR(info.totalDue - q.length)} مقطعًا، ابدأ جلسة جديدة لمتابعتها.`), btn('جلسة جديدة', 'primary', () => show('review')));
        if (info.weak && info.weak.length) { c.append(el('h4', '', 'آيات تحتاج مراجعة أكثر')); const ch = el('div', 'chips'); info.weak.forEach(w => ch.append(btn(w.label, 'chip weak', () => goRead(w.riwaya, w.surah, w.n)))); c.append(ch); }
        return;
      }
      const u = q[i]; const c = card(`المقطع ${AR(i + 1)} من ${AR(q.length)}`); host.append(c);
      c.append(bar(i * 100 / q.length), el('h2', '', u.label), el('p', 'muted', `الفاصل الحالي ${AR(u.interval)} يوم · مرات النسيان ${AR(u.lapses)}${u.overdue > 0 ? ' · متأخر ' + AR(u.overdue) + ' يوم' : ''}${u.weak ? ' · فيها آيات ضعيفة' : ''}`));
      const area = el('div', 'rev-area'); c.append(area);
      const grade = (sugg) => {
        const g = el('div', 'grades');
        GRADES.forEach(([t, v, cls]) => { const b = btn(t, 'grade ' + cls + (sugg === v ? ' sugg' : ''), async () => { await guard(api().ReviewUnit(u.id, v)); done++; i++; step(); }); g.append(b); });
        area.append(el('p', 'muted', 'كيف كان استرجاعك؟'), g);
      };
      const start = row(
        btn('استمع', '', () => guard(api().PlayHifz(u.riwaya, u.surah, u.from, u.to, 1, 1))),
        btn('أظهر الآيات', 'primary', async () => { start.remove(); const d = el('div'); area.append(d); showAyahs(d, await ayahsOf(u.riwaya, u.surah, u.from, u.to)); grade(0); }),
        btn('أكتبها من حفظي', '', () => { start.remove(); recallPanel(area, u.riwaya, u.surah, u.from, Math.min(u.to, u.from + 39), res => { area.querySelector('.grades')?.remove(); grade(res ? res.suggest : 0); }); }));
      area.append(start);
    };
    step();
  };

  SEC.recall = async (body, p) => {
    const riw = (p && p.riwaya) || S.riw;
    const c = card('إخفاء النص ومحاولة استرجاعه'); body.append(c);
    c.append(para('اختر مقطعًا واكتبه من حفظك، ثم قارن. أخطاؤك تُسجَّل لتظهر في «آيات تحتاج مراجعة أكثر».', 'muted'));
    const sSel = surahSelect(p ? p.surah : 1), f = numInput(p ? p.from : 1, 1, 286, '80px'), t = numInput(p ? p.to : 1, 1, 286, '80px');
    const host = el('div'); const go = btn('ابدأ', 'primary', () => {
      host.textContent = ''; const s = +sSel.value, fr = Math.max(1, +f.value || 1), to = Math.min(ayahCount(s), +t.value || fr);
      if (to - fr > 39) return toast('حتى ٤٠ آية في المرة');
      host.append(el('h3', '', lbl(s, fr, to)));
      recallPanel(host, riw, s, fr, to, res => { if (res) host.append(btn('أضِف هذا المقطع للمراجعة', '', async () => { const r = await guard(api().AddUnit(riw, s, fr, to)); if (r && r !== true) toast('أُضيف للمراجعة'); })); });
    });
    c.append(row(field('السورة', sSel), field('من آية', f), field('إلى آية', t), go), host);
    if (p) go.click();
  };

  /* ---------- quizzes ---------- */
  SEC.quiz = async (body) => {
    const c = card('اختبارات'); body.append(c);
    const type = el('select'); [['complete', 'إكمال الآية'], ['order', 'ترتيب الآيات'], ['similar', 'الكلمات المتشابهة']].forEach(([v, n]) => type.add(new Option(n, v)));
    const kind = el('select'); [['units', 'مقاطعي المحفوظة'], ['surah', 'سورة'], ['range', 'نطاق آيات'], ['all', 'القرآن كله']].forEach(([v, n]) => kind.add(new Option(n, v)));
    const sSel = surahSelect(1), f = numInput(1, 1, 286, '80px'), t = numInput(10, 1, 286, '80px'), n = numInput(8, 1, 20, '70px');
    const scopeRow = row(field('السورة', sSel), field('من آية', f), field('إلى آية', t));
    const upd = () => { scopeRow.hidden = !(kind.value === 'surah' || kind.value === 'range'); f.parentNode.hidden = t.parentNode.hidden = kind.value !== 'range'; };
    kind.onchange = upd; upd();
    const stage = el('div', 'quiz-stage');
    const go = btn('ابدأ الاختبار', 'primary', async () => {
      const sc = { riwaya: S.riw, kind: kind.value, surah: +sSel.value, from: +f.value || 1, to: +t.value || 0 };
      let qs;
      try {
        qs = type.value === 'complete' ? await api().QuizComplete(sc, +n.value || 8) : type.value === 'order' ? await api().QuizOrder(sc, Math.min(10, +n.value || 5), 4) : await api().QuizSimilar(sc, +n.value || 6);
      } catch (e) { stage.textContent = ''; stage.append(para(String(e.message || e), 'msg')); return; }
      runQuiz(stage, type.value, qs);
    });
    c.append(row(field('نوع الاختبار', type), field('من أين؟', kind), field('عدد الأسئلة', n), go), scopeRow, stage);
  };

  function runQuiz(stage, type, qs) {
    let i = 0, score = 0; const wrong = [];
    const step = () => {
      stage.textContent = '';
      if (i >= qs.length) {
        const c = card('النتيجة'); stage.append(c);
        c.append(para(`${AR(score)} من ${AR(qs.length)}`, 'big'), bar(score * 100 / qs.length));
        if (wrong.length) { c.append(el('h4', '', 'راجع هذه المواضع')); const ch = el('div', 'chips'); wrong.forEach(w => ch.append(btn(`${sname(w[0])} ${AR(w[1])}`, 'chip weak', () => goRead(w[2], w[0], w[1])))); c.append(ch); }
        c.append(btn('اختبار جديد', 'primary', () => show('quiz')));
        return;
      }
      const q = qs[i], c = card(`سؤال ${AR(i + 1)} من ${AR(qs.length)}`); stage.append(c);
      const finish = (ok, s, a, extra) => {
        if (ok) score++; else wrong.push([s, a, q.riwaya]);
        api().RecordQuiz(q.riwaya, s, a, ok);
        c.append(el('p', ok ? 'rok big' : 'rmiss big', ok ? 'أحسنت ✓' : 'ليست الإجابة الصحيحة'));
        if (extra) c.append(extra);
        c.append(btn(i + 1 < qs.length ? 'التالي' : 'النتيجة', 'primary', () => { i++; step(); }));
      };
      if (type === 'complete' || type === 'similar') {
        c.append(para(`${sname(q.surah || q.surah)} : ${AR(q.n)}`, 'muted'));
        c.append(el('p', 'revtext', type === 'complete' ? q.prompt + ' …' : q.prompt));
        if (type === 'similar') c.append(para('الآية قريبة من آية في: ' + q.other + '. اختر الكلمة الصحيحة هنا.', 'muted'));
        const opts = el('div', 'opts');
        q.options.forEach((o, k) => { const b = btn(o, 'opt', () => { $$('.opt', opts).forEach((x, j) => { x.disabled = true; x.classList.toggle('right', j === q.correct); }); b.classList.toggle('wrongpick', k !== q.correct); finish(k === q.correct, q.surah, q.n, el('p', 'revtext', q.full)); }); opts.append(b); });
        c.append(opts);
      } else {
        c.append(para(`رتّب آيات ${sname(q.surah)} كما وردت (اضغط الآيات بالترتيب):`, 'muted'));
        const chosen = [], picks = el('div', 'picks'), items = el('div', 'opts');
        q.items.forEach(it => { const b = btn(it.text, 'opt', () => { b.disabled = true; chosen.push(it); picks.append(el('div', 'pick', `${AR(chosen.length)}. ${it.text}`)); if (chosen.length === q.items.length) {
          const sorted = [...q.items].sort((x, y) => x.n - y.n), ok = chosen.every((x, k) => x.n === sorted[k].n);
          const ans = el('div'); ans.append(el('p', 'muted', 'الترتيب الصحيح:')); sorted.forEach(s => ans.append(el('div', 'pick', `${AR(s.n)}. ${s.text}`)));
          finish(ok, q.surah, q.from, ans);
        } }); items.append(b); });
        c.append(picks, items, btn('ابدأ الترتيب من جديد', '', () => step()));
      }
    };
    step();
  }

  /* ---------- recording and comparison ---------- */
  function drawEnv(canvas, a, b) {
    const ctx = canvas.getContext('2d'), w = canvas.width, h = canvas.height; ctx.clearRect(0, 0, w, h);
    const css = getComputedStyle(document.documentElement);
    const plot = (env, color) => { if (!env || !env.length) return; ctx.strokeStyle = color; ctx.lineWidth = 2; ctx.beginPath(); env.forEach((v, k) => { const x = k / (env.length - 1) * w, y = h - 6 - v * (h - 12); k ? ctx.lineTo(x, y) : ctx.moveTo(x, y); }); ctx.stroke(); };
    plot(b, '#5aa0ff'); plot(a, css.getPropertyValue('--gold').trim() || '#d6ae5b');
  }
  SEC.record = async (body, p) => {
    const c = card('تسجيل صوتك ومقارنته بالقارئ'); body.append(c);
    c.append(para('سجّل تلاوتك لآية، ثم استمع للقارئ ثم لنفسك. المقارنة هنا بالاستماع، مع مقارنة الطول وشكل الصوت (الوقفات والإيقاع). لا يحكم البرنامج على صحة التجويد أو المخارج، فاعرض تلاوتك على معلّم متقن.', 'muted'));
    const riw = (p && p.riwaya) || S.riw;
    const sSel = surahSelect(p ? p.surah : (S.sel ? S.sel.surah : 1)), ay = numInput(p ? p.ayah : (S.sel ? S.sel.ayah : 1), 1, 286, '80px');
    const recBtn = btn('ابدأ التسجيل', 'primary', async () => {
      if (await api().IsRecording()) { const info = await guard(api().RecStop()); recBtn.textContent = 'ابدأ التسجيل'; recBtn.classList.remove('recording'); if (info && info !== true) { toast('تم حفظ التسجيل'); list(); } }
      else { const r = await guard(api().RecStart(+sSel.value, +ay.value || 1)); if (r !== null) { recBtn.textContent = 'إيقاف وحفظ'; recBtn.classList.add('recording'); } }
    });
    const hear = btn('استمع للقارئ', '', () => guard(api().PlayRecitation(riw, +sSel.value, +ay.value || 1, +ay.value || 1)));
    const txt = el('div', 'revtext small'); const showTxt = async () => showAyahs(txt, await ayahsOf(riw, +sSel.value, +ay.value || 1, +ay.value || 1));
    sSel.onchange = ay.onchange = () => { showTxt(); list(); };
    const lst = el('div'), cmp = el('div');
    c.append(row(field('السورة', sSel), field('الآية', ay), recBtn, hear), txt, lst, cmp);
    async function list() {
      const recs = (await api().Recordings(+sSel.value, +ay.value || 1)) || []; lst.textContent = '';
      if (!recs.length) return lst.append(para('لا توجد تسجيلات لهذه الآية بعد.', 'muted'));
      lst.append(el('h4', '', 'تسجيلاتك'));
      for (const r of recs) {
        const when = new Date(+r.name.split('-')[2].replace('.wav', '') * 1000).toLocaleString('ar-EG');
        lst.append(row(el('span', 'grow', `${when} · ${AR(r.seconds)} ث`),
          btn('▶ تسجيلي', '', () => guard(api().PlayRecording(r.path))),
          btn('القارئ ثم أنا', '', () => guard(api().CompareListen(r.path, riw, +sSel.value, +ay.value || 1))),
          btn('قارن الشكل', '', () => compare(r)),
          btn('حذف', '', async () => { await api().DeleteRecording(r.path); list(); })));
      }
    }
    async function compare(r) {
      cmp.textContent = ''; cmp.append(para('جاري تحميل تلاوة القارئ…', 'muted'));
      const ref = await guard(api().RefEnvelope(riw, +sSel.value, +ay.value || 1)); cmp.textContent = '';
      if (!ref || ref === true) return;
      const cv = el('canvas'); cv.width = 720; cv.height = 140; drawEnv(cv, r.env, ref.env);
      const sim = await api().EnvSimilarity(r.env, ref.env);
      const pace = r.seconds / ref.seconds;
      cmp.append(el('h4', '', 'مقارنة الشكل'), cv,
        para('الذهبي: تلاوتك · الأزرق: القارئ (بعد مطابقة الطول الزمني)', 'muted'),
        para(`مدة تلاوتك ${AR(r.seconds)} ث، ومدة القارئ ${AR(ref.seconds)} ث ${pace > 1.25 ? '(أبطأ منه بوضوح)' : pace < 0.8 ? '(أسرع منه بوضوح)' : '(قريبة منه)'}`),
        para(`تشابه الإيقاع والوقفات: ${AR(sim)}٪ (تقريبي، لا يعني صحة النطق)`, 'big'));
    }
    showTxt(); list(); api().IsRecording().then(on => { if (on) { recBtn.textContent = 'إيقاف وحفظ'; recBtn.classList.add('recording'); } });
  };

  /* ---------- schedule ---------- */
  SEC.schedule = async (body) => {
    const sch = await api().PlanSchedule(60);
    const c = card('الجدول'); body.append(c);
    if (!sch.days || !sch.days.length) { c.append(para('أنشئ خطة حفظ أولًا ليظهر الجدول.'), btn('الخطط', 'primary', () => show('plans'))); return; }
    if (sch.finish) c.append(para(`تنتهي الخطة تقريبًا في ${AR(sch.finish)}`, 'big'));
    const views = el('div', 'subnav small'), host = el('div');
    const cell = (d) => `${d.dayOff ? 'إجازة' : d.label || '—'}`;
    const render = (v) => {
      $$('button', views).forEach(b => b.classList.toggle('on', b.dataset.v === v)); host.textContent = '';
      if (v === 'day') {
        const d = sch.days[0];
        host.append(para(`${WD[d.weekday]} ${AR(d.date)}`, 'big'), para(d.dayOff ? 'إجازة: مراجعة فقط' : `الجديد: ${cell(d)} (${AR(d.ayahs)} آية، ${AR(d.pages)} صفحة)`), para(`المراجعات المتوقعة: ${AR(d.due)}`));
        host.append(btn('افتح ورد اليوم', 'primary', () => show('today')));
      } else if (v === 'week') {
        const t = el('table', 'tbl'); t.append(...['اليوم', 'التاريخ', 'الجديد', 'صفحات', 'مراجعات'].map(h => el('th', '', h)));
        sch.days.slice(0, 7).forEach(d => { const r = el('tr'); [WD[d.weekday], AR(d.date), cell(d), d.pages ? AR(d.pages) : '—', AR(d.due)].forEach(x => r.append(el('td', '', x))); t.append(r); });
        host.append(t);
      } else {
        const g = el('div', 'cal'); ['السبت', 'الأحد', 'الاثنين', 'الثلاثاء', 'الأربعاء', 'الخميس', 'الجمعة'].forEach(n => g.append(el('div', 'h', n)));
        const days = sch.days.slice(0, 35); for (let k = 0; k < (days[0].weekday + 1) % 7; k++) g.append(el('div'));
        let total = 0; days.forEach(d => { total += d.pages || 0; const x = el('div', 'cc' + (d.dayOff ? ' off' : '')); x.append(el('b', '', AR(+d.date.slice(8))), el('small', '', d.dayOff ? 'إجازة' : d.pages ? `${AR(d.pages)} ص` : '—'), el('small', 'due', d.due ? `${AR(d.due)} مراجعة` : '')); x.title = d.label || ''; g.append(x); });
        host.append(g, para(`مجموع الجديد في هذه الفترة: ${AR(Math.round(total * 10) / 10)} صفحة`, 'muted'));
      }
    };
    [['day', 'يومي'], ['week', 'أسبوعي'], ['month', 'شهري']].forEach(([v, n]) => { const b = btn(n, '', () => render(v)); b.dataset.v = v; views.append(b); });
    c.append(views, host); render('week');
  };

  /* ---------- statistics ---------- */
  SEC.stats = async (body) => {
    const st = await api().HifzStats(S.riw);
    const c = card('إحصائيات الحفظ (' + riwName() + ')'); body.append(c);
    const grid = el('div', 'stats');
    [[`${AR(st.percent)}٪`, 'من القرآن محفوظ'], [AR(st.memAyahs), 'آية محفوظة'], [AR(st.memPages), 'صفحة تقريبًا'], [AR(st.units), 'مقطعًا في المراجعة'], [AR(st.dueNow), 'مستحق الآن'],
      [AR(st.streak), 'أيام متتالية'], [`${AR(st.retention)}٪`, 'نسبة التذكّر (٣٠ يومًا)'], [`${AR(st.quizAcc)}٪`, 'دقة الاختبارات'], [AR(st.weak), 'آية ضعيفة']]
      .forEach(([v, l]) => { const d = el('div', 'stat'); d.append(el('b', '', v), el('span', '', l)); grid.append(d); });
    c.append(grid, bar(st.percent));
    if (st.planFinish) c.append(para(`الخطة النشطة (${AR(st.planProgress)}٪) تنتهي تقريبًا في ${AR(st.planFinish)}`, 'muted'));
    const jc = card('الأجزاء (الأغمق = محفوظ أكثر)'); body.append(jc);
    const heat = el('div', 'heat'); st.juz.forEach(j => { const x = el('div', 'hc', AR(j.juz)); x.style.setProperty('--a', j.total ? j.mem / j.total : 0); x.title = `الجزء ${AR(j.juz)}: ${AR(j.mem)} من ${AR(j.total)} آية`; heat.append(x); }); jc.append(heat);
    const dc = card(`آخر ٣٠ يومًا · جديد ${AR(st.new30)} آية · مراجعات ${AR(st.reviews30)} · أيام نشطة ${AR(st.activeDays)}`); body.append(dc);
    const mx = Math.max(1, ...st.days.map(d => d.new * 3 + d.reviews)), bars = el('div', 'bars');
    st.days.forEach(d => { const b = el('div', 'bcol'); const nw = el('i', 'bn'), rv = el('i', 'br'); nw.style.height = (d.new * 3 / mx * 100) + '%'; rv.style.height = (d.reviews / mx * 100) + '%'; b.title = `${d.date}: جديد ${d.new} · مراجعات ${d.reviews}`; b.append(nw, rv); bars.append(b); });
    dc.append(bars, para('الذهبي: جديد · الأزرق: مراجعات', 'muted'));
    if (st.surahs && st.surahs.length) {
      const sc = card('السور'); body.append(sc);
      st.surahs.forEach(s => { const r = el('div', 'srow'); r.append(el('span', '', `${AR(s.surah)}. ${s.name}`), bar(s.mem * 100 / s.total), el('small', '', `${AR(s.mem)}/${AR(s.total)}`)); sc.append(r); });
    }
  };

  /* ---------- plans ---------- */
  const ORDERS = [['mushaf', 'من الفاتحة إلى الناس'], ['reverse', 'من الناس إلى الفاتحة (الأقصر أولًا)'], ['juz30_mushaf', 'جزء عمّ (من الناس) ثم من البقرة'], ['custom', 'سور أختارها بنفسي']];
  SEC.plans = async (body) => {
    const plans = (await api().Plans()) || [];
    const lc = card('خططي'); body.append(lc);
    if (!plans.length) lc.append(para('لا توجد خطط. أنشئ خطتك الأولى من النموذج بالأسفل.', 'muted'));
    const form = card('خطة جديدة (الرواية: ' + riwName() + ')'); let editing = null;
    const name = el('input'); name.placeholder = 'اسم الخطة'; name.value = 'ختم الحفظ';
    const order = el('select'); ORDERS.forEach(([v, n]) => order.add(new Option(n, v)));
    const surahs = el('select'); surahs.multiple = true; surahs.size = 7; S.surahs.forEach(s => surahs.add(new Option(`${AR(s.number)}. ${s.name.replace(/^سورة\s*/, '')}`, s.number)));
    const unit = el('select'); [['page', 'صفحة'], ['line', 'سطر'], ['ayah', 'آية']].forEach(([v, n]) => unit.add(new Option(n, v)));
    const amount = numInput(0.5, 0.05, 604, '90px'); amount.step = 0.05;
    const target = el('input'); target.type = 'date';
    const off = el('div', 'offdays'); const offs = WD.map((d, k) => { const l = el('label', 'chk'); const i = el('input'); i.type = 'checkbox'; i.value = k; if (k === 5) i.checked = true; l.append(i, ' ' + d); off.append(l); return i; });
    const cw = el('div'); const upd = () => { cw.hidden = order.value !== 'custom'; }; order.onchange = upd; upd(); cw.append(field('اختر السور (Ctrl للتعدد، وتُحفظ بترتيب المصحف)', surahs));
    const years = numInput(3, 0.25, 30, '80px'), calc = btn('احسب الكمية', '', () => {
      const activeFrac = (7 - offs.filter(i => i.checked).length) / 7, days = (+years.value || 1) * 365 * activeFrac;
      unit.value = 'page'; amount.value = Math.max(0.05, Math.round(604 / days * 20) / 20); toast(`الكمية المقترحة: ${AR(amount.value)} صفحة يوميًا`);
    });
    
    const save = btn('حفظ الخطة', 'primary', async () => {
      const r = await guard(api().SavePlan({ id: editing || '', riwaya: S.riw, name: name.value, order: order.value, surahs: [...surahs.selectedOptions].map(o => +o.value), unit: unit.value, amount: +amount.value, daysOff: offs.filter(i => i.checked).map(i => +i.value), start: '', target: target.value }));
      if (r && r !== true) { toast('تم حفظ الخطة'); show('plans'); }
    });
    form.append(row(field('الاسم', name), field('الترتيب', order)), cw,
      row(field('الكمية اليومية', amount), field('الوحدة', unit), field('أريد الانتهاء قبل (اختياري)', target)),
      el('p', 'muted', 'مع تاريخ الانتهاء تتكيّف الكمية تلقائيًا: لو فاتتك أيام توزّع الخطة المتبقي على الأيام الباقية.'),
      el('h4', '', 'أيام الإجازة من الحفظ الجديد'), off,
      row(field('أو احسب الكمية لختم الحفظ خلال (سنة)', years), calc), row(save, btn('خطة جديدة', '', () => show('plans'))));
    body.append(form);
    for (const p of plans) {
      const r = el('div', 'chunk' + (p.active ? ' active' : ''));
      r.append(el('b', '', p.name), el('span', 'muted', ` ${ORDERS.find(o => o[0] === p.order)[1]} · ${AR(p.amount)} ${({ page: 'صفحة', line: 'سطر', ayah: 'آية' })[p.unit]} يوميًا${p.target ? ' · حتى ' + AR(p.target) : ''}`), bar(p.progress));
      const sS = surahSelect(1), aS = numInput(1, 1, 286, '70px');
      r.append(row(
        p.active ? el('span', 'badge', 'النشطة') : btn('اجعلها النشطة', '', async () => { await api().SetActivePlan(p.id); show('plans'); }),
        btn('تعديل', '', () => { editing = p.id; name.value = p.name; order.value = p.order; upd(); [...surahs.options].forEach(o => o.selected = (p.surahs || []).includes(+o.value)); unit.value = p.unit; amount.value = p.amount; target.value = p.target || ''; offs.forEach(i => i.checked = (p.daysOff || []).includes(+i.value)); form.firstChild.textContent = 'تعديل: ' + p.name; form.scrollIntoView(); }),
        btn('حذف', '', async () => { await api().DeletePlan(p.id); show('plans'); })));
      r.append(row(el('small', 'muted', 'أكمل من آية معيّنة (ما قبلها يُعتبر محفوظًا):'), sS, aS, btn('ضبط', '', async () => { const x = await guard(api().SetPlanProgress(p.id, +sS.value, +aS.value || 1)); if (x !== null) { toast('تم الضبط'); show('plans'); } })));
      lc.append(r);
    }
  };

  /* ---------- my passages ---------- */
  SEC.units = async (body) => {
    const units = (await api().HifzUnits()) || [];
    const add = card('إضافة مقطع محفوظ للمراجعة (الرواية: ' + riwName() + ')'); body.append(add);
    const sSel = surahSelect(1), f = numInput(1, 1, 286, '80px'), t = numInput(1, 1, 286, '80px');
    sSel.onchange = () => { t.max = f.max = ayahCount(+sSel.value); };
    add.append(row(field('السورة', sSel), field('من آية', f), field('إلى آية', t), btn('أضِف', 'primary', async () => { const r = await guard(api().AddUnit(S.riw, +sSel.value, +f.value || 1, +t.value || +f.value || 1)); if (r && r !== true) { toast('أُضيف'); show('units'); } })));
    const lc = card(`مقاطعي (${AR(units.length)})`); body.append(lc);
    if (!units.length) lc.append(para('لا توجد مقاطع بعد.', 'muted'));
    const tbl = el('table', 'tbl'); if (units.length) { tbl.append(...['المقطع', 'الاستحقاق', 'الفاصل', 'السهولة', 'النسيان', ''].map(h => el('th', '', h))); lc.append(tbl); }
    units.forEach(u => { const r = el('tr'); const a = el('a', 'lnk', u.label); a.onclick = () => goRead(u.riwaya, u.surah, u.from); const d = el('td'); d.append(a);
      r.append(d, el('td', '', u.overdue >= 0 ? (u.overdue ? `متأخر ${AR(u.overdue)} يوم` : 'اليوم') : `بعد ${AR(-u.overdue)} يوم`), el('td', '', AR(u.interval) + ' يوم'), el('td', '', AR(u.ease)), el('td', '', AR(u.lapses)));
      const x = el('td'); x.append(btn('حذف', '', async () => { await api().RemoveUnit(u.id); show('units'); })); r.append(x); tbl.append(r); });
  };
})();
