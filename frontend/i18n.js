'use strict';
/* English interface. The Arabic text in the page is replaced phrase by phrase from the table
   below (longest phrase first), as it is added to the page. The Quran, tafsir and adhkar texts
   are never touched. To add another language: copy EN to a new table (e.g. FR) and register it in TABLES. */
const EN = {
  // ----- navigation -----
  "ملاوي قرآن": "Malawy Qraan", "ملاوي": "Malawy", "قرآن": "Quran", "المصحف": "Quran", "الحفظ": "Memorise", "الورد": "Daily wird",
  "الأذكار": "Adhkar", "المواقيت": "Prayer times", "التقويم": "Calendar", "رمضان": "Ramadan", "الراديو": "Radio", "الإعدادات": "Settings",
  // ----- reader -----
  "السابق (→)": "Previous (→)", "التالي (←)": "Next (←)", "تبديل العرض": "Toggle view", "عرض الصفحة": "Page view", "عرض السورة": "Surah view",
  "تركيز": "Focus", "وضع التركيز (F)": "Focus mode (F)", "خروج": "Exit", "الرواية": "Riwaya", "تنسيق": "Format", "تنسيق القراءة": "Reading format",
  "علامات الوقف": "Waqf marks", "معنى علامات الوقف": "Meaning of waqf marks", "وضع الحفظ": "Memorise mode", "إظهار الآيات": "Show verses",
  "إخفاء الآيات للحفظ": "Hide verses to memorise", "✓ أتممت الصفحة": "✓ Page done", "تسجيل الصفحة في الورد": "Log this page in your wird",
  "حجم الخط": "Font size", "المسافة بين الأسطر": "Line spacing", "عرض سطر القراءة": "Text column width", "المظهر": "Theme", "ليلي": "Night", "نهاري": "Day",
  "قراءة مريحة (سيبيا)": "Comfortable reading (sepia)", "تلقائي حسب الوقت": "Automatic by time of day", "فلتر دافئ للعين": "Warm eye-comfort filter",
  "تلوين علامات الوقف": "Colour the waqf marks", "تلوين أحكام التجويد": "Colour the tajweed rules", "تتبّع الآية أثناء التلاوة": "Follow the verse during recitation",
  "ألوان التجويد": "Tajweed colours", "م: وقف لازم": "م: obligatory stop", "ج: وقف جائز": "ج: permissible stop", "قلى: الوقف أولى": "قلى: stopping is better",
  "صلى: الوصل أولى": "صلى: continuing is better", "لا: لا يُوقف عليه": "لا: do not stop here", "∴ معانقة: يُوقف على أحد الموضعين": "∴ mu'anaqa: stop at one of the two places",
  "سكتة": "Brief pause", "معانقة": "Mu'anaqa", "الحزب": "Hizb", "بداية الحزب وأرباعه، والابتداء يكون من أول الآية أو الجملة التامة بعد الوقف": "Start of a hizb and its quarters. Begin again from the start of the verse or the complete phrase after a stop.",
  "ربع الحزب": "Quarter hizb", "نصف الحزب": "Half hizb", "ثلاثة أرباع الحزب": "Three-quarters hizb", "أول الحزب": "Start of hizb", "ثلاثة أرباعه": "Three quarters",
  "ربع": "Quarter", "نصف": "Half", "الجزء": "Juz", "جزء": "Juz", "حزب": "Hizb", "الأجزاء": "Juz", "الأحزاب": "Hizb", "السور": "Surahs", "الإشارات": "Bookmarks",
  "النتائج": "Results", "ملاحظاتي": "My notes", "انتقال": "Go to", "اذهب": "Go", "سورة وآية": "Surah and verse", "صفحة": "page", "الصفحة ١–٦٠٤": "Page 1–604",
  "الجزء ١–٣٠": "Juz 1–30", "الحزب ١–٦٠": "Hizb 1–60", "الآية": "Verse", "آية": "verses", "السورة": "Surah", "سورة": "Surah",
  "مكية": "Meccan", "مدنية": "Medinan", "بحث": "Search", "نوع البحث": "Search type", "جزء من كلمة أو عبارة": "Part of a word or phrase",
  "كلمات كاملة بالترتيب": "Whole words in order", "كل الكلمات بأي ترتيب": "All words, any order",
  "ابحث في الآيات، أو اكتب رقمًا مثل ٢:٢٥٥": "Search verses, or type a reference like 2:255", "لا نتائج": "No results", "نتيجة": "results",
  "(بعد تجاهل الألف والهمزة)": "(ignoring alef and hamza)", "لا توجد إشارات بعد. اضغط على آية ثم «إشارة».": "No bookmarks yet. Tap a verse, then “Bookmark”.",
  "لا توجد ملاحظات بعد. اضغط على آية ثم «ملاحظة».": "No notes yet. Tap a verse, then “Note”.",
  "رقم الجزء من ١ إلى ٣٠": "Juz number is 1 to 30", "رقم الحزب من ١ إلى ٦٠": "Hizb number is 1 to 60", "رقم الصفحة من ١ إلى ٦٠٤": "Page number is 1 to 604",
  "التنقل بالصفحة متاح في رواية حفص": "Page navigation is available in the Hafs riwaya",
  "اضغط على الآية لإظهارها": "Tap a verse to reveal it", "اختر آية أولًا": "Choose a verse first",
  // actions
  "استمع": "Listen", "من هنا": "From here", "إيقاف": "Stop", "تنزيل السورة": "Download surah", "تنزيل تلاوة هذه السورة للاستماع بدون إنترنت": "Download this surah's recitation for offline listening",
  "عدد مرات التكرار": "Repeat count", "كرّر الآية": "Repeat verse", "إشارة": "Bookmark", "نسخ": "Copy", "ملاحظة": "Note", "متشابهات": "Similar", "مواضع": "Places",
  "تفسير": "Tafsir", "حفظ": "Save", "إغلاق (Esc)": "Close (Esc)", "تفسير وترجمة": "Tafsir & translation", "ملاحظتي": "My note", "آيات متشابهة": "Similar verses",
  "مواضع الآية": "Where this verse occurs", "حفظ هذه الآية": "Memorise this verse", "ترجمة": "Translation", "تفسير:": "Tafsir:", "ترجمة:": "Translation:",
  "حفظ الملاحظة": "Save note", "حذف": "Delete", "اكتب ملاحظتك على هذه الآية…": "Write your note on this verse…", "تم الحفظ": "Saved", "تم الحذف": "Deleted",
  "تم النسخ": "Copied", "تعذّر النسخ": "Could not copy", "تمت إضافة الإشارة": "Bookmark added", "تم حذف الإشارة": "Bookmark removed",
  "لا يوجد نص لهذه الآية": "No text for this verse", "جاري التحميل…": "Downloading…", "أعد المحاولة": "Try again",
  "تحميل": "Download", "(مرة واحدة)": "(once)", "هذه:": "This one:", "تلك:": "That one:", "تشابه": "similarity",
  "بحث نصّي عن الآيات التي تشترك مع هذه الآية في أغلب كلماتها، وليس قائمة المتشابهات المعتمدة عند علماء الفن. الكلمات المختلفة مظلّلة.": "A text search for verses that share most of their words with this one. It is not the scholars’ official list of mutashabihat. Differing words are highlighted.",
  "لم أجد آيات مشابهة بدرجة كافية.": "No sufficiently similar verses found.",
  "لا تتكرر هذه الآية بنصّها في موضع آخر من القرآن. جرّب «آيات متشابهة» لمواضع التشابه الجزئي.": "This verse does not occur verbatim elsewhere in the Quran. Try “Similar verses” for partial matches.",
  "تتكرر هذه الآية": "This verse occurs", "مرة. قارن ما قبلها وما بعدها في كل موضع:": "times. Compare what comes before and after in each place:",
  "قبلها": "Before", "بعدها": "After",
  "حدّد المقطع الذي تحفظه": "Choose the passage you are memorising", "السورة فيها": "the surah has", "من آية": "From verse", "إلى آية": "To verse",
  "تكرار كل آية": "Repeat each verse", "تكرار المقطع": "Repeat the passage", "أضِف للمراجعة": "Add to review", "استمع بالتكرار": "Listen with repetition",
  "اخبر نفسي (إخفاء واسترجاع)": "Test myself (hide and recall)", "سجّل صوتي": "Record my voice", "أُضيف المقطع إلى مراجعتك": "Passage added to your review",
  "تم تسجيل صفحة": "Page logged:", "في وردك": "in your wird", "بدأ تنزيل السورة. تابع التقدم من تبويب الراديو": "Surah download started. Follow it in the Radio tab",
  // riwayat / notices
  "حفص عن عاصم": "Hafs from ʿAsim", "ورش عن نافع": "Warsh from Nafiʿ", "قالون عن نافع": "Qalun from Nafiʿ", "(ورش)": "(Warsh)", "(قالون)": "(Qalun)",
  "ترقيم الآيات حسب هذه الرواية، وصفحات المصحف غير متاحة فيها.": "Verses are numbered by this riwaya, and mushaf pages are not available in it.",
  "التفسير والصوت غير متاحين لأن آياتها غير مربوطة بأرقام حفص.": "Tafsir and audio are unavailable because its verses are not mapped to Hafs numbers.",
  "لأفضل عرض اختر ملف الخط من الإعدادات.": "For the best display choose the font file in Settings.", "جاري تحميل": "Downloading",
  "تعذّر تحميل ملف الخط": "Could not load the font file", "جاري تحميل بيانات التجويد…": "Downloading tajweed data…",
  // setup
  "تحميل نص المصحف": "Download the Quran text", "تحميل المصحف": "Download the Quran",
  "النص بالرسم العثماني (رواية حفص) يُحمَّل مرة واحدة من alquran.cloud ويُتحقَّق منه (١١٤ سورة و٦٢٣٦ آية) ثم يُحفظ على جهازك.": "The Uthmani text (Hafs) is downloaded once from alquran.cloud, verified (114 surahs and 6,236 verses) and saved on your device.",
  "لو كنت حمّلت المصحف من نسخة سابقة من البرنامج فأعد التحميل الآن لتفعيل الأحزاب والمزايا الجديدة.": "If you downloaded the Quran with an earlier version, download it again now to enable hizb navigation and the new features.",
  "حمّل المصحف أولًا من تبويب «المصحف».": "Download the Quran first from the Quran tab.", "حمّل المصحف أولًا من تبويب المصحف": "Download the Quran first from the Quran tab",
  // ----- hifz -----
  "اليوم": "Today", "المراجعة": "Review", "استرجاع": "Recall", "الاختبارات": "Quizzes", "تسجيل صوتي": "Voice recording", "الجدول": "Schedule", "الإحصائيات": "Statistics",
  "الخطط": "Plans", "مقاطعي": "My passages", "ورد الحفظ اليوم": "Today’s memorisation", "أنشئ خطة": "Create a plan",
  "لا توجد خطة حفظ بعد. أنشئ خطة تناسب وقتك، وستحدد لك البرنامج كل يوم.": "No memorisation plan yet. Create a plan that fits your time and it will set your programme every day.",
  "تقدّم الخطة": "Plan progress", "بهذا المعدل تنتهي الخطة تقريبًا في": "At this pace the plan finishes around",
  "أتممت الخطة كلها، ما شاء الله. راجع محفوظك بانتظام.": "You have completed the whole plan, ma shaa Allah. Review what you have memorised regularly.",
  "اليوم إجازة في خطتك. راجع محفوظك فقط.": "Today is a day off in your plan. Just review.", "أتممت ورد اليوم ✓ تقبّل الله منك.": "Today’s portion is done ✓ May Allah accept it from you.",
  "الجديد اليوم:": "New today:", "صفحة تقريبًا": "pages approx.", "اقرأ": "Read", "اختبر نفسي": "Test myself", "حفظت عددًا من الآيات فقط؟": "Memorised only some verses?",
  "الكل": "All", "أتممت الحفظ ✓": "Memorisation done ✓", "تم تسجيل حفظك، وأُضيف للمراجعة غدًا": "Your memorisation is logged and added to review tomorrow",
  "عندك": "You have", "مقطعًا مستحقًا للمراجعة اليوم.": "passages due for review today.", "ابدأ المراجعة": "Start review", "لا مراجعة مستحقة اليوم ✓": "Nothing due for review today ✓",
  "لم تضف مقاطع للمراجعة بعد. ما تحفظه من خطتك يُضاف تلقائيًا، أو أضف مقاطع من تبويب «مقاطعي».": "No passages in review yet. What you memorise from your plan is added automatically, or add passages from “My passages”.",
  "محفوظ هذا الأسبوع (مراجعة قريبة)": "Memorised this week (close review)", "آيات تحتاج مراجعة أكثر": "Verses that need more review",
  "انتهت مراجعة اليوم": "Today’s review is finished", "راجعت": "You reviewed", "مقطعًا. بارك الله فيك.": "passages. May Allah bless you.", "لا توجد مراجعات مستحقة الآن ✓": "No reviews due now ✓",
  "بقي": "remaining", "مقطعًا، ابدأ جلسة جديدة لمتابعتها.": "passages, start a new session to continue.", "جلسة جديدة": "New session", 
  "من": "of", "الفاصل الحالي": "Current interval", "يوم": "days", "مرات النسيان": "times forgotten", "متأخر": "overdue", "فيها آيات ضعيفة": "has weak verses",
  "أظهر الآيات": "Show the verses", "أكتبها من حفظي": "Type it from memory", "كيف كان استرجاعك؟": "How was your recall?", "نسيت": "Forgot", "صعب": "Hard", "جيد": "Good", "سهل": "Easy",
  "إخفاء النص ومحاولة استرجاعه": "Hide the text and try to recall it", "اختر مقطعًا واكتبه من حفظك، ثم قارن. أخطاؤك تُسجَّل لتظهر في «آيات تحتاج مراجعة أكثر».": "Choose a passage and type it from memory, then compare. Your mistakes are recorded so they show up under “Verses that need more review”.",
  "ابدأ": "Start", "حتى ٤٠ آية في المرة": "Up to 40 verses at a time", "أضِف هذا المقطع للمراجعة": "Add this passage to review", "أُضيف للمراجعة": "Added to review",
  "اكتب ما تحفظه هنا دون النظر في المصحف…": "Type what you remember here without looking at the mushaf…", "تلميح: أول كلمة": "Hint: first word", "أول كلمة:": "First word:",
  "تحقّق": "Check", "أظهر الآيات": "Show the verses", "الدقة:": "Accuracy:", "كلمات زائدة أو خاطئة كتبتها:": "Extra or wrong words you typed:", "الأخضر صحيح، والأحمر كلمات نسيتها أو أخطأت فيها.": "Green is correct; red marks words you forgot or got wrong.",
  "اختبارات": "Quizzes", "إكمال الآية": "Complete the verse", "ترتيب الآيات": "Order the verses", "الكلمات المتشابهة": "Similar words", "نوع الاختبار": "Quiz type", "من أين؟": "From where?",
  "مقاطعي المحفوظة": "My memorised passages", "نطاق آيات": "Verse range", "القرآن كله": "The whole Quran", "عدد الأسئلة": "Number of questions", "ابدأ الاختبار": "Start the quiz",
  "سؤال": "Question", "أحسنت ✓": "Well done ✓", "ليست الإجابة الصحيحة": "Not the right answer", "التالي": "Next", "النتيجة": "Result", "راجع هذه المواضع": "Review these places", "اختبار جديد": "New quiz",
  "رتّب آيات": "Put the verses of", "كما وردت (اضغط الآيات بالترتيب):": "in order (tap the verses in sequence):", "الترتيب الصحيح:": "Correct order:", "ابدأ الترتيب من جديد": "Start the ordering again",
  "الآية قريبة من آية في:": "This verse is close to one in:", "اختر الكلمة الصحيحة هنا.": "Choose the right word here.",
  "تسجيل صوتك ومقارنته بالقارئ": "Record your voice and compare with the reciter",
  "سجّل تلاوتك لآية، ثم استمع للقارئ ثم لنفسك. المقارنة هنا بالاستماع، مع مقارنة الطول وشكل الصوت (الوقفات والإيقاع). لا يحكم البرنامج على صحة التجويد أو المخارج، فاعرض تلاوتك على معلّم متقن.": "Record your recitation of a verse, then listen to the reciter and to yourself. The comparison is by listening, plus length and sound shape (pauses and rhythm). The app does not judge tajweed or articulation, so show your recitation to a qualified teacher.",
  "ابدأ التسجيل": "Start recording", "إيقاف وحفظ": "Stop and save", "استمع للقارئ": "Listen to the reciter", "تم حفظ التسجيل": "Recording saved", "تسجيلاتك": "Your recordings",
  "لا توجد تسجيلات لهذه الآية بعد.": "No recordings of this verse yet.", "▶ تسجيلي": "▶ My recording", "القارئ ثم أنا": "Reciter, then me", "قارن الشكل": "Compare shape", "مقارنة الشكل": "Shape comparison",
  "جاري تحميل تلاوة القارئ…": "Loading the reciter’s recitation…", "الذهبي: تلاوتك · الأزرق: القارئ (بعد مطابقة الطول الزمني)": "Gold: your recitation · Blue: the reciter (after matching duration)",
  "مدة تلاوتك": "Your recitation lasts", "ومدة القارئ": "and the reciter’s lasts", "(أبطأ منه بوضوح)": "(clearly slower)", "(أسرع منه بوضوح)": "(clearly faster)", "(قريبة منه)": "(close to it)",
  "تشابه الإيقاع والوقفات:": "Rhythm and pause similarity:", "(تقريبي، لا يعني صحة النطق)": "(approximate; it does not mean the pronunciation is right)",
  "أنشئ خطة حفظ أولًا ليظهر الجدول.": "Create a memorisation plan first so the schedule can show.", "تنتهي الخطة تقريبًا في": "The plan finishes around", "يومي": "Daily", "أسبوعي": "Weekly", "شهري": "Monthly",
  "إجازة": "Day off", "إجازة: مراجعة فقط": "Day off: review only", "الجديد:": "New:", "المراجعات المتوقعة:": "Expected reviews:", "افتح ورد اليوم": "Open today’s portion", "الاثنين": "Monday", "الثلاثاء": "Tuesday",
  "الأربعاء": "Wednesday", "الخميس": "Thursday", "الجمعة": "Friday", "السبت": "Saturday", "الأحد": "Sunday", "التاريخ": "Date", "الجديد": "New", "صفحات": "pages", "مراجعات": "reviews", "مراجعة": "review",
  "ص": "p.", "ث": "s", "مجموع الجديد في هذه الفترة:": "Total new in this period:",
  "إحصائيات الحفظ": "Memorisation statistics", "من القرآن محفوظ": "of the Quran memorised", "آية محفوظة": "verses memorised", "صفحة تقريبًا": "pages approx.", "مقطعًا في المراجعة": "passages in review", "مستحق الآن": "due now",
  "أيام متتالية": "day streak", "نسبة التذكّر (٣٠ يومًا)": "Retention (30 days)", "دقة الاختبارات": "Quiz accuracy", "آية ضعيفة": "weak verses", "الخطة النشطة": "Active plan", "تنتهي تقريبًا في": "finishes around",
  "الأجزاء (الأغمق = محفوظ أكثر)": "Juz (darker = more memorised)", "آخر ٣٠ يومًا": "Last 30 days", "جديد": "new", "أيام نشطة": "active days", "الذهبي: جديد · الأزرق: مراجعات": "Gold: new · Blue: reviews",
  "خططي": "My plans", "لا توجد خطط. أنشئ خطتك الأولى من النموذج بالأسفل.": "No plans. Create your first plan with the form below.", "خطة جديدة": "New plan", "اسم الخطة": "Plan name", "ختم الحفظ": "Complete memorisation",
  "الترتيب": "Order", "من الفاتحة إلى الناس": "From Al-Fatihah to An-Nas", "من الناس إلى الفاتحة (الأقصر أولًا)": "From An-Nas to Al-Fatihah (shortest first)", "جزء عمّ (من الناس) ثم من البقرة": "Juz ʿAmma (from An-Nas) then from Al-Baqarah",
  "سور أختارها بنفسي": "Surahs I choose myself", "اختر السور (Ctrl للتعدد، وتُحفظ بترتيب المصحف)": "Choose surahs (Ctrl for several; kept in mushaf order)", "الكمية اليومية": "Daily amount", "الوحدة": "Unit", "سطر": "line", "صفحة تقريبًا ": "pages approx.",
  "أريد الانتهاء قبل (اختياري)": "I want to finish before (optional)", "مع تاريخ الانتهاء تتكيّف الكمية تلقائيًا: لو فاتتك أيام توزّع الخطة المتبقي على الأيام الباقية.": "With a finish date the amount adapts by itself: if you miss days, the rest is spread over the remaining days.",
  "أيام الإجازة من الحفظ الجديد": "Days off from new memorisation", "أو احسب الكمية لختم الحفظ خلال (سنة)": "Or work out the amount to finish memorising within (years)", "احسب الكمية": "Work out the amount",
  "الكمية المقترحة:": "Suggested amount:", "صفحة يوميًا": "pages a day", "حفظ الخطة": "Save plan", "تم حفظ الخطة": "Plan saved", "يوميًا": "a day", "حتى": "until", "النشطة": "Active", "اجعلها النشطة": "Make active", "تعديل": "Edit", "تعديل:": "Edit:",
  "أكمل من آية معيّنة (ما قبلها يُعتبر محفوظًا):": "Continue from a given verse (what comes before counts as memorised):", "ضبط": "Set", "تم الضبط": "Set",
  "إضافة مقطع محفوظ للمراجعة": "Add a memorised passage to review", "الرواية:": "Riwaya:", "أضِف": "Add", "أُضيف": "Added", "لا توجد مقاطع بعد.": "No passages yet.", "المقطع": "Passage", "الاستحقاق": "Due", "الفاصل": "Interval", "السهولة": "Ease", "النسيان": "Lapses",
  "بعد": "in", "يوم ": "days",
  // ----- wird -----
  "الورد اليومي والختمة": "Daily wird and khatma", "صفحات اليوم": "Pages today", "هدف اليوم": "Today’s goal", "من ٦٠٤ صفحة": "of 604 pages", "ختمات مكتملة": "Completed khatmas",
  "أريد ختمة في (يوم)": "I want a khatma in (days)", "احسب هدفي اليومي": "Work out my daily goal", "متابعة من أول صفحة لم أقرأها": "Continue from the first page I haven’t read", "سجّل قراءتي من صفحة": "Log my reading from page", "إلى صفحة": "To page",
  "تسجيل": "Log", "في المصحف: اضغط «✓ أتممت الصفحة» لتسجيل الصفحة الحالية مباشرة.": "In the Quran tab: press “✓ Page done” to log the current page directly.", "المسبحة": "Tasbih", "الذكر": "Dhikr", "الهدف": "Target", "تصفير": "Reset",
  "اضغط الزر أو مفتاح المسافة للعدّ، والعدّ يُحفظ لكل ذكر.": "Press the button or the space bar to count; the count is saved for each dhikr.", "سبحان الله": "SubhanAllah", "الحمد لله": "Alhamdulillah", "الله أكبر": "Allahu Akbar",
  "لا إله إلا الله": "La ilaha illa Allah", "أستغفر الله": "Astaghfirullah", "اللهم صلِّ على محمد": "Allahumma salli ala Muhammad", "ما شاء الله، أتممت": "Ma shaa Allah, you completed", "أتممت وردك اليوم، تقبّل الله منك.": "You completed today’s wird, may Allah accept it.",
  "باقي": "remaining", "صفحة على وردك اليوم. وبهذا المعدل تنتهي الختمة خلال": "pages of today’s wird. At this pace the khatma finishes in", "يومًا.": "days.", "تم التسجيل": "Logged", "اكتب رقم الصفحة": "Enter the page number",
  // ----- prayer / calendar -----
  "الصلاة القادمة": "Next prayer", "الفجر": "Fajr", "الشروق": "Sunrise", "الظهر": "Dhuhr", "العصر": "Asr", "المغرب": "Maghrib", "العشاء": "Isha", "الإمساك": "Imsak", "اتجاه القبلة": "Qibla direction",
  "بالدرجات من الشمال الحقيقي": "in degrees from true north", "ش": "N", "تصدير جدول شهر كامل (CSV)": "Export a full month’s timetable (CSV)", "تصدير": "Export", "تم حفظ الجدول": "Timetable saved",
  "الأذان حاليًا إشعار بدون صوت، لأنك لم تختر ملف الأذان بعد.": "The adhan is currently a silent notification because you have not chosen an adhan file yet.", "اختيار ملف الأذان": "Choose adhan file",
  "تم حفظ ملف الأذان": "Adhan file saved", "حان الآن موعد أذان": "It is now time for the adhan of",
  "اليوم ": "Today", "ميلادي": "Gregorian", "هجري": "Hijri", "حوّل إلى هجري": "Convert to Hijri", "حوّل إلى ميلادي": "Convert to Gregorian", "تحويل التاريخ": "Date converter", "السنة": "Year", "الشهر": "Month",
  "محرم": "Muharram", "صفر": "Safar", "ربيع الأول": "Rabiʿ al-Awwal", "ربيع الآخر": "Rabiʿ al-Thani", "جمادى الأولى": "Jumada al-Ula", "جمادى الآخرة": "Jumada al-Akhira", "رجب": "Rajab", "شعبان": "Shaʿban",
  "شوال": "Shawwal", "ذو القعدة": "Dhul-Qiʿda", "ذو الحجة": "Dhul-Hijja", "يناير": "January", "فبراير": "February", "مارس": "March", "أبريل": "April", "مايو": "May", "يونيو": "June", "يوليو": "July", "أغسطس": "August",
  "سبتمبر": "September", "أكتوبر": "October", "نوفمبر": "November", "ديسمبر": "December", "هـ": "AH",
  "رأس السنة الهجرية": "Islamic New Year", "يوم عاشوراء": "Day of Ashura", "المولد النبوي الشريف": "Prophet’s Birthday", "الإسراء والمعراج": "Isra and Miʿraj", "ليلة النصف من شعبان": "Night of mid-Shaʿban",
  "أول أيام رمضان": "First day of Ramadan", "ليلة القدر (يُرجّح)": "Laylat al-Qadr (likely)", "عيد الفطر المبارك": "Eid al-Fitr", "يوم عرفة": "Day of Arafah", "عيد الأضحى المبارك": "Eid al-Adha",
  "غير صحيح": "Invalid", "تاريخ غير صحيح": "Invalid date", "تاريخ هجري غير صحيح": "Invalid Hijri date", "شهر غير صحيح": "Invalid month", "سنة هجرية غير صحيحة": "Invalid Hijri year",
  // ----- radio -----
  "الآن:": "Now playing:", "لا شيء يعمل": "Nothing playing", "محطات البث المباشر": "Live stations", "تشغيل": "Play", "إضافة محطة": "Add station", "اسم المحطة": "Station name", "رابط البث https://...": "Stream URL https://...",
  "إذاعة القرآن الكريم من القاهرة": "Holy Quran Radio, Cairo", "إذاعة متنوعة لكبار القراء": "Mixed radio of famous reciters", "مشاري العفاسي": "Mishary Alafasy", "تلاوة سورة": "Recite a surah", "من سورة": "From surah", "إلى سورة": "To surah",
  "تنزيل التلاوة للاستماع بدون إنترنت": "Download recitation for offline listening", "تُنزَّل تلاوة القارئ المختار للرواية المفتوحة في المصحف، وتُشغَّل من جهازك تلقائيًا حين تتوفر.": "The chosen reciter’s recitation for the riwaya open in the Quran tab is downloaded, and played from your device automatically when available.",
  "تنزيل": "Download", "إلغاء": "Cancel", "حذف التلاوات المنزّلة": "Delete downloaded recitations", "اضغط مرة أخرى للتأكيد": "Press again to confirm", "حُذفت التلاوات المنزّلة": "Downloaded recitations deleted",
  "المنزَّل:": "Downloaded:", "ملفًا": "files", "ميغابايت": "MB", "لم تُنزَّل تلاوات بعد.": "No recitations downloaded yet.", "بدأ التنزيل…": "Download started…", "أُلغي التنزيل": "Download cancelled", "اكتمل التنزيل": "Download complete", "تعذّر": "failed:",
  "مؤقّت النوم": "Sleep timer", "أوقف الصوت بعد المدة": "Stop the sound after the time", "إلغاء المؤقّت": "Cancel timer", "١٥ دقيقة": "15 minutes", "٣٠ دقيقة": "30 minutes", "ساعة": "1 hour", "ساعة ونصف": "1.5 hours",
  "سيتوقف الصوت بعد المدة المحددة": "The sound will stop after the chosen time", "تم إلغاء المؤقّت": "Timer cancelled", "تم اختيار القارئ": "Reciter chosen", "اكتب الاسم ورابطًا يبدأ بـ http": "Enter a name and a link starting with http",
  "حمّل المصحف أولًا من تبويب «المصحف»": "Download the Quran first from the Quran tab",
  // ----- adhkar -----
  "تحميل الأذكار": "Download the adhkar", "الأذكار من مجموعة «حصن المسلم» (مشروع Islamic-Pro-azkar-API). تُحمَّل مرة واحدة ثم تعمل بدون إنترنت. لم أكتب نصًّا واحدًا منها بنفسي.": "The adhkar come from the “Hisn al-Muslim” collection (Islamic-Pro-azkar-API project). They are downloaded once and then work offline. Not one text was typed by the app’s author.",
  "أذكار الصباح": "Morning adhkar", "أذكار المساء": "Evening adhkar", "أذكار النوم": "Sleep adhkar", "أذكار بعد الصلاة": "Adhkar after prayer", "ابحث في تصنيفات الأذكار": "Search adhkar categories",
  "أتممت أذكار الصباح": "I completed the morning adhkar", "أتممت أذكار المساء": "I completed the evening adhkar", "تقبّل الله منك": "May Allah accept it from you", "المصدر: حصن المسلم (مشروع Islamic-Pro-azkar-API). الأذكار الصباحية والمسائية في مجموعة واحدة.": "Source: Hisn al-Muslim (Islamic-Pro-azkar-API project). Morning and evening adhkar are one collection.",
  "بعد السلام": "after the salam", "بعد الصلاة": "after prayer", "النوم": "sleep",
  // ----- ramadan -----
  "إمساكية رمضان": "Ramadan imsakiya", "السنة الهجرية": "Hijri year", "اعرض": "Show", "تصدير CSV": "Export CSV", "ختمة رمضان (٣٠ يومًا)": "Ramadan khatma (30 days)", "هدفك اليومي الآن لختمة في ٣٠ يومًا (تبويب الورد)": "Your daily goal now finishes a khatma in 30 days (Wird tab)",
  "يبدأ": "begins", "ويمتد": "and lasts", "رقم اليوم": "Day no.", "تتبّع الصيام والقضاء": "Fasting and qada tracker", "صمت اليوم (رمضان)": "I fasted today (Ramadan)", "صمت اليوم (قضاء)": "I fasted today (qada)", "صمت اليوم (نافلة)": "I fasted today (voluntary)",
  "إلغاء تسجيل اليوم": "Clear today’s log", "أيام عليّ قضاؤها": "Days I owe", "أضف إلى ما عليّ": "Add to what I owe", "أنقص": "Reduce", "قضاء": "Qada", "نافلة": "Voluntary", "صيام اليوم": "Today’s fast", "صيام رمضان": "Ramadan fasting",
  "تم حفظ الإمساكية": "Imsakiya saved",
  // ----- settings -----
  "الموقع والمواقيت": "Location and prayer times", "الدولة": "Country", "المدينة": "City", "المنطقة الزمنية": "Time zone", "خط العرض": "Latitude", "خط الطول": "Longitude", "اسم المكان": "Place name", "مكان آخر (إدخال يدوي)": "Other place (manual entry)",
  "اختر مدينة من القائمة، أو اختر «مكان آخر» وأدخل الإحداثيات والمنطقة الزمنية بنفسك لأي مكان في العالم.": "Choose a city from the list, or choose “Other place” and enter the coordinates and time zone yourself for anywhere in the world.",
  "طريقة الحساب": "Calculation method", "زاوية الفجر": "Fajr angle", "زاوية العشاء": "Isha angle", "العصر بالمذهب الحنفي": "Asr by the Hanafi school", "تعديل (دقائق)": "adjustment (minutes)", 
  "حدّد موقعي تلقائيًا": "Detect my location", "يُرسل عنوان IP لخدمة تحديد موقع عامة عند الضغط فقط.": "Sends your IP address to a public geolocation service, only when you press the button.", "جاري تحديد الموقع…": "Detecting location…", "موقعي": "My location",
  "راجع البيانات ثم اضغط «حفظ الإعدادات»": "Review the details, then press “Save settings”", "التقويم الهجري": "Hijri calendar", "أم القرى (الجدول الرسمي)": "Umm al-Qura (official table)", "حسابي (جدولي)": "Arithmetical (tabular)", "تعديل التاريخ الهجري (أيام)": "Adjust the Hijri date (days)",
  "الأذان": "Adhan", "تفعيل الأذان": "Enable the adhan", "إشعار سطح المكتب": "Desktop notification", "أذان الصلوات (ملف على جهازك أو رابط)": "Adhan (a file on your device, or a link)", "اضغط «اختيار ملف»": "Press “Choose file”", "اختيار ملف": "Choose file", "تجربة": "Test",
  "أذان الفجر (اختياري)": "Fajr adhan (optional)", "لو فاضي يُستخدم نفس الأذان": "If empty, the same adhan is used", "مستوى الصوت": "Volume", "تحميل من رابط": "Download from a link", "تحميل واستخدام": "Download and use", "إيقاف الصوت": "Stop sound", "اكتب رابط ملف الأذان": "Enter the adhan file link", "تم تحميل الأذان": "Adhan downloaded",
  "التنبيهات": "Reminders", "تنبيه قبل الأذان": "Reminder before the adhan", "بدون": "None", "٥ دقائق": "5 minutes", "١٠ دقائق": "10 minutes", "١٥ دقيقة": "15 minutes", "٢٠ دقيقة": "20 minutes",
  "تذكير سورة الكهف يوم الجمعة": "Surat al-Kahf reminder on Friday", "تذكير بالصيام (الاثنين والخميس والأيام البيض وعرفة وعاشوراء)": "Fasting reminder (Mondays, Thursdays, white days, Arafah, Ashura)", "آية اليوم عند الشروق": "Verse of the day at sunrise",
  "تذكير أذكار الصباح والمساء": "Morning and evening adhkar reminder", "تنبيه الإمساك في رمضان": "Imsak alert in Ramadan", "الإمساك قبل الفجر بـ (دقيقة)": "Imsak before Fajr by (minutes)", "هذه التنبيهات تصدر من أيقونة الصينية، فلازم تكون شغّالة.": "These reminders come from the tray icon, so it must be running.",
  "القراءة": "Reading", "القارئ": "Reciter", "الثيم": "Theme", "اللغة والتشغيل": "Language and startup", "لغة الواجهة": "Interface language", "تشغيل الأذان والأيقونة مع بداية الجلسة": "Start the adhan and the tray icon at login",
  "النسخ الاحتياطي والمزامنة": "Backup and sync", "تصدير نسخة احتياطية (zip)": "Export a backup (zip)", "استرجاع من نسخة": "Restore from a backup", "مجلد المزامنة بين الأجهزة": "Folder to sync between devices", "غير محدد": "Not set", "اختيار مجلد": "Choose folder", "مزامنة الآن": "Sync now", "إيقاف المزامنة": "Stop syncing",
  "اختر مجلدًا تزامنه أداة تستخدمها أصلًا (Syncthing أو Nextcloud أو Dropbox). تُدمج إشاراتك وملاحظاتك وحفظك ومراجعتك في ملف واحد، وتتم المزامنة تلقائيًا عند فتح البرنامج وإغلاقه. ما تحذفه على جهاز قد يعود من جهاز آخر.": "Choose a folder that a tool you already use keeps in sync (Syncthing, Nextcloud or Dropbox). Your bookmarks, notes, memorisation and review are merged into one file, and syncing happens automatically when the app opens and closes. Something you delete on one device may come back from another.",
  "تم حفظ النسخة الاحتياطية": "Backup saved", "تم اختيار المجلد": "Folder chosen", "أُوقفت المزامنة": "Syncing stopped", "جاري المزامنة…": "Syncing…", "تمت المزامنة": "Synced",
  "خطوط الروايات": "Riwaya fonts", "رواية ورش وقالون تحتاج خط مجمع الملك فهد المخصص لها ليظهر الرسم بدقة. اختر ملف الخط (ttf أو otf أو woff2) من جهازك، ويمكن أيضًا استخدام خط مخصص لحفص.": "Warsh and Qalun need the King Fahd Complex font made for them to display the script accurately. Choose the font file (ttf, otf or woff2) from your device. A custom font can also be used for Hafs.",
  "تغيير الخط": "Change font", "اختيار ملف الخط": "Choose font file", "إزالة": "Remove", "تم حفظ الخط": "Font saved", "حفظ الإعدادات": "Save settings", "تم الحفظ": "Saved", "الإحداثيات غير صحيحة": "Invalid coordinates", "المنطقة الزمنية غير معروفة، مثال: Europe/London": "Unknown time zone, e.g. Europe/London",
  // ----- common errors from the engine -----
  "نسخة المصحف قديمة (بدون الأحزاب): أعد تحميل المصحف": "The saved Quran is an old copy (no hizb data): download it again",
  "لا توجد خطة نشطة": "No active plan", "لا يوجد ورد متبقٍ اليوم": "Nothing left to do today", "الخطة غير موجودة": "Plan not found", "الوحدة غير موجودة": "Passage not found", "هذا المقطع مضاف بالفعل": "This passage was already added",
  "نطاق الآيات غير صحيح": "Invalid verse range", "نطاق غير صحيح (حتى ٤٠ آية)": "Invalid range (up to 40 verses)", "اختر مجلد المزامنة أولًا": "Choose the sync folder first", "لا توجد بيانات لحفظها بعد": "There is no data to save yet",
  "القرآن غير محمّل بعد": "The Quran has not been downloaded yet", "لا يوجد قارئ متاح لهذه الرواية حاليًا": "No reciter is available for this riwaya yet", "لا يوجد صوت لهذه الآيات في هذه الرواية": "No audio for these verses in this riwaya",
  "التقويم": "Calendar", "الإحداثيات": "Coordinates", "عدد الآيات": "Number of verses", "عدد السور": "Number of surahs",
  "اللغة": "Language", "النسخة": "Copy", "التنقل": "Navigation", "أخرى": "Other", "الاسم": "Name", "يومًا": "days", "مراجعة": "reviews", "حمّل المصحف أولًا": "Download the Quran first", "العربية": "Arabic",
  // ----- self-check, guide, palette -----
  "الفحص الذاتي": "Self-check", "افحص النظام": "Check the system", "افحص الاتصال": "Check the connection", "انسخ تقرير المشكلة": "Copy a problem report", "أعد دليل الإعداد": "Run the setup guide again",
  "نُسخ تقرير المشكلة": "Problem report copied", "انسخ التقرير من هنا": "Copy the report from here",
  "أهلًا بك في ملاوي قرآن": "Welcome to Malawy Qraan", "هذا دليل سريع من ٥ خطوات لضبط البرنامج. يمكنك تخطّيه وإعادته من الإعدادات في أي وقت.": "A quick 5-step guide to set the app up. You can skip it and run it again from Settings at any time.",
  "لغة الواجهة ": "Interface language", "موقعك": "Your location", "المواقيت والقبلة تُحسب من موقعك. اختر مدينتك أو دع البرنامج يحدّدها (يُرسل عنوان IP لخدمة عامة عند الضغط فقط).": "Prayer times and the qibla are worked out from your location. Choose your city or let the app detect it (your IP address goes to a public service only when you press the button).",
  "تم. يمكنك تغيير طريقة الحساب من الإعدادات.": "Done. You can change the calculation method in Settings.", "استخدم هذه المدينة": "Use this city", "تم.": "Done.",
  "نص المصحف": "Quran text", "✓ المصحف محمّل.": "✓ The Quran is downloaded.", "لم يُحمَّل بعد (يحتاج إنترنت مرة واحدة).": "Not downloaded yet (needs the internet once).", "✓ تم التحميل.": "✓ Downloaded.",
  "اختر ملف صوت الأذان (تسجيل مرخّص للاستخدام الشخصي). بدونه يصلك إشعار صامت فقط.": "Choose an adhan audio file (a recording licensed for personal use). Without it you only get a silent notification.",
  "✓ تم اختيار ملف الأذان.": "✓ Adhan file chosen.", "لم تختر ملفًا بعد.": "No file chosen yet.", "جاهز": "All set", "نصائح سريعة:": "Quick tips:",
  "Ctrl+K: انتقال سريع إلى أي سورة أو آية أو صفحة أو أمر.": "Ctrl+K: jump to any surah, verse, page or command.",
  "اضغط على أي آية لتظهر أزرارها: استماع، تكرار، إشارة، ملاحظة، تفسير، حفظ.": "Tap any verse to see its buttons: listen, repeat, bookmark, note, tafsir, memorise.",
  "من الإعدادات: «افحص النظام» يخبرك بما ينقص ويقول كيف تصلحه.": "In Settings, “Check the system” tells you what is missing and how to fix it.",
  "بياناتك كلها في مجلد واحد، ويمكن أخذ نسخة احتياطية أو مزامنتها.": "All your data is in one folder, and you can back it up or sync it.",
  "السابق": "Back", "التالي": "Next", "إنهاء": "Finish", "تخطَّ الدليل": "Skip the guide",
  "اذهب إلى أي مكان: سورة، آية ٢:٢٥٥، جزء، صفحة، أو اكتب أمرًا (Ctrl+K)": "Go anywhere: surah, verse 2:255, juz, page, or type a command (Ctrl+K)", "بحث سريع": "Quick search",
  "تبويب": "Tab", "أمر": "Command", "تبديل وضع التركيز": "Toggle focus mode", "ابدأ المراجعة الذكية": "Start the smart review", "ورد الحفظ اليوم ": "Today’s memorisation", "إحصائيات الحفظ ": "Memorisation statistics",
  "الفحص الذاتي للنظام": "System self-check", "دليل الإعداد": "Setup guide", "الآية ": "Verse", "سورة رقم": "Surah number", "بحث ": "Search",
  "mpv — تشغيل الصوت (التلاوة والأذان والراديو)": "mpv — audio playback (recitation, adhan, radio)", "notify-send — إشعارات سطح المكتب": "notify-send — desktop notifications", "أداة التسجيل الصوتي": "Voice recording tool",
  "ffmpeg — مقارنة شكل الصوت (اختياري)": "ffmpeg — sound-shape comparison (optional)", "نص المصحف ": "Quran text", "بيانات التجويد (اختياري)": "Tajweed data (optional)", "الأذكار (اختياري)": "Adhkar (optional)", "ملف الأذان": "Adhan file",
  "أيقونة الصينية والأذان التلقائي": "Tray icon and automatic adhan", "المنطقة الزمنية ": "Time zone", "الموقع": "Location", "خط عربي للمصحف": "Arabic font for the Quran",
  "من تبويب المصحف اضغط «تحميل المصحف»": "In the Quran tab press “Download the Quran”", "فعّل «تلوين أحكام التجويد» من زر «تنسيق»": "Turn on “Colour the tajweed rules” from the Format button",
  "من تبويب الأذكار اضغط «تحميل الأذكار»": "In the Adhkar tab press “Download the adhkar”", "من الإعدادات اضغط «اختيار ملف» في قسم الأذان": "In Settings press “Choose file” in the Adhan section",
  "اختر مدينتك من الإعدادات": "Choose your city in Settings", "اختر مدينتك أو أدخل الإحداثيات في الإعدادات": "Choose your city or enter the coordinates in Settings",
  "ثبّت خطًا قرآنيًا: ttf-amiri (AUR) أو ttf-scheherazade-new أو noto-fonts": "Install a Quranic font: ttf-amiri (AUR), ttf-scheherazade-new or noto-fonts",
  "لا اتصال": "No connection", "تأكد من الإنترنت أو الجدار الناري": "Check the internet or the firewall", "المصدر لا يردّ كما ينبغي الآن؛ أعد المحاولة لاحقًا": "The source is not answering properly right now; try again later",
  "alquran.cloud — نص المصحف والتفسير": "alquran.cloud — Quran text and tafsir", "everyayah.com — التلاوة": "everyayah.com — recitation", "quran-json — ورش وقالون": "quran-json — Warsh and Qalun", "GitHub — الأذكار والتجويد": "GitHub — adhkar and tajweed",
  // misc words
  "اليوم:": "Today:", "الكهف": "Al-Kahf", "ملفًا ": "files", "دقيقة": "min", "دقائق": "min", "مقطعًا": "passages", "نص": "text", "حفظ ": "Save", "موضعًا": "places", "مرة": "times",
};
// words that are only translated when they are the whole text (as a fragment they would damage other sentences)
const EXACT_ONLY = new Set(['حفظ', 'ش', 'ربع', 'نصف', 'جزء', 'حزب', 'سورة', 'تعديل', 'الكل', 'اللغة', 'النسخة', 'أخرى', 'نص', 'الاسم']);
const TABLES = { en: EN };
let _i18n = { lang: 'ar', re: null, map: null, cache: new Map(), obs: null };
const AR_DIG = '٠١٢٣٤٥٦٧٨٩';
const skipSel = '.leaf, .basmala, .sura b, .revtext, .ay, .snip, .dl, .ctx, .opt, .pick, .dtext, .sh-text, textarea, .recall-out .revtext, [data-noi18n], mark';
const hasAr = s => /[\u0600-\u06FF]/.test(s);

function buildI18n(lang) {
  const table = TABLES[lang]; if (!table) return;
  const map = new Map(Object.entries(table).map(([k, v]) => [k.trim(), v]));
  // surah names -> English names (never overriding a UI word such as the prayer Fajr)
  (S.surahs || []).forEach(s => { const n = s.name.replace(/^سورة\s*/, ''); if (!map.has(n)) map.set(n, s.englishName); });
  const keys = [...map.keys()].filter(k => k && !EXACT_ONLY.has(k)).sort((a, b) => b.length - a.length);
  const esc = k => k.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const L = '\\u0621-\\u065F\\u0670-\\u06D3\\u06FA-\\u06FF'; // Arabic letters and marks (not the Arabic comma or digits)
  _i18n.re = new RegExp('(^|[^' + L + '])(' + keys.map(esc).join('|') + ')(?=$|[^' + L + '])', 'g');
  _i18n.map = map; _i18n.cache.clear();
}
function trStr(s) {
  if (_i18n.lang === 'ar' || !hasAr(s)) return s;
  const hit = _i18n.cache.get(s); if (hit !== undefined) return hit;
  const t = s.trim(); let out;
  if (_i18n.map.has(t)) out = s.replace(t, _i18n.map.get(t));
  else out = s.replace(_i18n.re, (m, pre, key) => pre + _i18n.map.get(key));
  out = out.replace(/[٠-٩]/g, d => AR_DIG.indexOf(d)).replace(/٪/g, '%').replace(/[،]/g, ',').replace(/ ، /g, ', ');
  _i18n.cache.set(s, out); return out;
}
function trNode(n) {
  if (n.nodeType === 3) {
    const p = n.parentElement; if (!p || p.closest(skipSel) || !hasAr(n.nodeValue)) return;
    if (n.__ar === undefined) n.__ar = n.nodeValue;
    const v = trStr(n.nodeValue); if (v !== n.nodeValue) n.nodeValue = v;
  } else if (n.nodeType === 1) {
    if (n.closest(skipSel)) return;
    for (const a of ['title', 'placeholder', 'aria-label']) if (n.hasAttribute(a)) {
      const v = n.getAttribute(a); if (hasAr(v)) { if (!n.dataset['ar' + a]) n.dataset['ar' + a] = v; n.setAttribute(a, trStr(v)); }
    }
    for (const c of n.childNodes) trNode(c);
  }
}
function untrNode(n) {
  if (n.nodeType === 3) { if (n.__ar !== undefined) { n.nodeValue = n.__ar; n.__ar = undefined; } }
  else if (n.nodeType === 1) {
    for (const a of ['title', 'placeholder', 'aria-label']) { const k = 'ar' + a; if (n.dataset[k]) { n.setAttribute(a, n.dataset[k]); delete n.dataset[k]; } }
    n.childNodes.forEach(untrNode);
  }
}
function setLang(lang) {
  lang = TABLES[lang] ? lang : 'ar';
  if (lang === _i18n.lang && (lang === 'ar' || _i18n.re)) { if (lang !== 'ar') trNode(document.body); return; }
  if (_i18n.obs) { _i18n.obs.disconnect(); _i18n.obs = null; }
  if (_i18n.lang !== 'ar') untrNode(document.body);
  _i18n.lang = lang; LANG = lang;
  document.documentElement.lang = lang; document.documentElement.dir = lang === 'ar' ? 'rtl' : 'ltr';
  if (lang === 'ar') return;
  buildI18n(lang); trNode(document.body);
  _i18n.obs = new MutationObserver(muts => {
    _i18n.obs.disconnect();
    for (const m of muts) {
      if (m.type === 'childList') m.addedNodes.forEach(trNode);
      else if (m.type === 'characterData') trNode(m.target);
      else if (m.type === 'attributes') trNode(m.target);
    }
    _i18n.obs.observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ['title', 'placeholder'] });
  });
  _i18n.obs.observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ['title', 'placeholder'] });
}
/* the surah names are known only after the Quran is loaded: rebuild so they are translated too */
window.i18nRefresh = () => { if (_i18n.lang !== 'ar') { buildI18n(_i18n.lang); trNode(document.body); } };
