# نشر اللعبة أونلاين (Fly.io)

اللعبة لما تتنشر بتشتغل في **الوضع المستضاف**: الناس بتعمل حساب (إيميل وباسورد أو Google)، وكل حساب فيه كذا لاعب، والمساعد بيرد من خلال Claude API بمفتاحك.

## مرة واحدة: التجهيز

1. سطّب flyctl وسجّل دخول:
   ```bash
   brew install flyctl
   ```
   ```bash
   fly auth login
   ```
2. اختار اسم للتطبيق وغيّره في `fly.toml` في `app` وفي `ORBITAL_PUBLIC_URL` (لازم يبقوا نفس الاسم، مثلاً `https://my-orbital.fly.dev`).
3. اعمل التطبيق والمساحة اللي بتتحفظ فيها الحسابات والتقدم:
   ```bash
   fly apps create my-orbital
   ```
   ```bash
   fly volumes create orbital_data --size 3 --region fra
   ```
4. حط الأسرار (مش بتتكتب في أي ملف):
   ```bash
   fly secrets set ORBITAL_INVITES="kepler-2026,friends-01" ANTHROPIC_API_KEY="sk-ant-..."
   ```
   - `ORBITAL_INVITES`: أكواد الدعوة مفصولة بفاصلة. أي حد يعمل حساب جديد لازم يكتب كود منهم. لو سبتها فاضية، التسجيل يبقى مفتوح لأي حد.
   - `ANTHROPIC_API_KEY`: مفتاح Claude API بتاعك للمساعد وتقييم الكود. من غيره المساعد مش هيرد.
   - `ORBITAL_AI_DAILY` (في `fly.toml`): عدد أسئلة المساعد وتقييمات الكود لكل حساب في اليوم. الافتراضي 40.

## الدخول بـ Google (اختياري)

1. في [Google Cloud Console](https://console.cloud.google.com/apis/credentials): اعمل OAuth client من نوع **Web application**.
2. في **Authorized redirect URIs** حط: `https://my-orbital.fly.dev/auth/google/callback`
3. حط المفتاحين:
   ```bash
   fly secrets set GOOGLE_CLIENT_ID="..." GOOGLE_CLIENT_SECRET="..."
   ```
زرار "كمّل بحساب Google" بيظهر لوحده لما المفتاحين يتحطوا. نفس الزرار بيدخّل اللي عنده حساب، وبيعمل حساب جديد للي أول مرة (بكود دعوة لو التسجيل محتاج دعوة). لو فيه حساب بنفس الإيميل، Google بيتربط بيه.

**على جهازك (`make run` / `make restart`):**

1. في نفس الـ OAuth client زوّد redirect URI تاني: `http://127.0.0.1:7777/auth/google/callback`
2. اعمل ملف `.orbital.env` جنب الـ Makefile (مش بيترفع على git) وحط فيه:
   ```
   GOOGLE_CLIENT_ID=...
   GOOGLE_CLIENT_SECRET=...
   ```
3. شغّل `make restart`.

## النشر

```bash
fly deploy
```

في `fly logs` لازم تلاقي السطر `player network: loopback only`، ده معناه إن كود اللاعبين اتمنع من الإنترنت.

بعد ما يخلص افتح `https://my-orbital.fly.dev` وابعت للناس اللينك وكود دعوة.

- **تشوف اللوجز:** `fly logs`
- **نسخة احتياطية:** الحسابات والتقدم كلهم في `/data/saves` على الـ volume. عشان تعمل snapshot: `fly volumes snapshots create <volume-id>`

## الأمان: إيه اللي اتعمل وإيه حدوده

السيرفر بيشغّل كود Go بيكتبه أي حد عنده حساب، فاتعمل الآتي:

- **مستخدم منفصل:** كل كود اللاعبين (والـ `go build` نفسه) بيشتغل كمستخدم اسمه `player` من غير صلاحيات، مش كالسيرفر.
- **الحسابات محمية:** الحسابات والجلسات في `/data/saves/auth` ومحدش يقدر يقرالهم غير السيرفر.
- **الأسرار مخفية:** مفاتيح API و Google بتتشال من البيئة قبل ما أي برنامج لاعب يشتغل، فبرامج اللاعبين مبتشوفهاش.
- **مفيش إنترنت لكود اللاعبين:** برامج اللاعبين ممنوعة من الإنترنت ومسموحلها بس بـ localhost (اللي المستعمرة محتاجاه).
- **حدود للموارد:** فيه حد لعدد العمليات، وحجم الملفات، والملفات المفتوحة، ووقت التشغيل.
- **حماية الدخول:** محاولات الدخول الغلط ليها حد (10 كل ربع ساعة)، والباسوردات متخزنة بـ PBKDF2.

**حدود لازم تعرفها (مناسبة للتجربة مع ناس مدعوين):**

- كل اللاعبين بيتشاركوا نفس مستخدم `player`. يعني كود لاعب نظرياً يقدر يقرا ملفات تقدم لاعب تاني (الكود والنجوم والمستعمرة)، بس **مش** الحسابات ولا الباسوردات.
- لو هتفتحها لأي حد، الخطوة الجاية إن كل حساب ياخد مستخدم منفصل.
- السيرفر بيشغّل برنامج لاعب واحد في نفس الوقت. ده كويس لعدد صغير من الناس، ولو العدد زاد كبّر الـ VM.
- المهمات اللي محتاجة Postgres أو Mongo أو Kafka مش هتشتغل أونلاين، لأن الخدمات دي مش موجودة على السيرفر.
- فتح المهمة في VS Code بيشتغل بس لما اللعبة شغالة على جهازك.

## تجربتها على جهازك قبل النشر

```bash
docker build -t orbital .
```
```bash
docker run --rm --cap-add NET_ADMIN -p 8080:8080 -v orbital-data:/data -e ORBITAL_PUBLIC_URL=http://localhost:8080 -e ORBITAL_INVITES=test orbital
```
وافتح http://localhost:8080.
