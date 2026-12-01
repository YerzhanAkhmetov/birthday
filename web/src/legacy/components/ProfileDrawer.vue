<!-- «Мой профиль» из макета (#profileDrawer, раунд 5 п.10, решение 22). Любая роль, только про себя.
     Фото, «Я в календаре» (если связан с человеком), контакты, личка Telegram, смена пароля.
     Всё применяется по «Сохранить»: профиль → фото → пароль. -->
<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import AppSelect from "shared/ui/AppSelect.vue";
import DatePicker from "shared/ui/DatePicker.vue";
import PasswordInput from "shared/ui/PasswordInput.vue";
import { api, ApiError } from "shared/api/http";
import type { IMeDTO } from "shared/model/auth.dto";
import { CIRCLE, famName, loadAll, store } from "legacy/lib/data";
import { next, yearsText } from "shared/lib/dates";
import { commonError, fieldError } from "shared/lib/errors";
import { askDelete, toast } from "shared/lib/overlay";
import { onPhoneInput, onPhoneKey, phoneRest, showPhone } from "shared/lib/phone";
import { changePassword, loadSession, session } from "legacy/lib/session";
import { ROLE, ROLE_COLOR, avatarUrl, colorVars, initials, plural } from "shared/lib/ui";

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ close: [] }>();

const me = computed(() => session.me!);
const pp = computed(() => store.people.find((p) => p.id === +me.value.person_id));

const f = reactive({
  last: "", first: "", middle: "", date: "", noYear: false,
  phone: "", email: "",
  dmTime: "09:00", dmBefore: "0", dmFriends: true, dmColleagues: true, dmRelatives: false,
  old: "", new1: "", new2: "",
});
const err = reactive({ last: "", first: "", date: "", phone: "", email: "", old: "", new1: "", new2: "", file: "" });
// фото: undefined — не трогали; null — удалить; строка — новое (base64 JPEG 256×256)
const photo = ref<string | null | undefined>(undefined);
const photoUrl = ref(""); // что показываем в круге
const busy = ref(false);
const openNo = ref(0);
const fileEl = ref<HTMLInputElement>();
const refs = { last: ref<HTMLInputElement>(), first: ref<HTMLInputElement>(), phone: ref<HTMLInputElement>(), email: ref<HTMLInputElement>(), old: ref<InstanceType<typeof PasswordInput>>(), new1: ref<InstanceType<typeof PasswordInput>>(), new2: ref<InstanceType<typeof PasswordInput>>() };
const { last: lastEl, first: firstEl, phone: phoneEl, email: emailEl, old: oldEl, new1: new1El, new2: new2El } = refs;
const dateEl = ref<InstanceType<typeof DatePicker>>();

const clearErr = () => Object.assign(err, { last: "", first: "", date: "", phone: "", email: "", old: "", new1: "", new2: "", file: "" });

watch(
  () => props.open,
  async (v) => {
    if (!v) return stopTgWait();
    if (!store.loaded) await loadAll().catch(() => {}); // нужна своя запись в календаре и семьи
    const m = me.value;
    const p = pp.value;
    Object.assign(f, {
      last: p?.last ?? "", first: p?.first ?? "", middle: p?.middle ?? "", date: p?.date ?? "", noYear: p?.noYear ?? false,
      phone: showPhone(m.phone), email: m.email,
      dmTime: m.dm_time || "09:00", dmBefore: String(m.dm_days_before), dmFriends: m.dm_friends, dmColleagues: m.dm_colleagues, dmRelatives: m.dm_relatives,
      old: "", new1: "", new2: "",
    });
    clearErr();
    photo.value = undefined;
    photoUrl.value = avatarUrl(m.id, m.avatar_version);
    openNo.value++;
  },
);

const vars = computed(() => colorVars(ROLE_COLOR[me.value.role]));
const beforeOpts = [
  { value: "0", label: "Нет, только в день" },
  { value: "1", label: "За 1 день" },
  { value: "3", label: "За 3 дня" },
  { value: "7", label: "За неделю" },
];

// ---- Фото: обрезаем по центру в квадрат 256×256 (аватар везде круглый, лишнее не шлём). Бэк всё равно пересоберёт.
function pickPhoto(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  err.file = "";
  if (!file || !file.type.startsWith("image/") || file.size > 5 * 1024 * 1024) {
    err.file = "Это не картинка или файл больше 5 МБ.";
    return;
  }
  const img = new Image();
  img.onload = () => {
    const c = document.createElement("canvas");
    const k = Math.min(img.width, img.height);
    c.width = c.height = 256;
    c.getContext("2d")!.drawImage(img, (img.width - k) / 2, (img.height - k) / 2, k, k, 0, 0, 256, 256);
    const url = c.toDataURL("image/jpeg", 0.85);
    URL.revokeObjectURL(img.src);
    photo.value = url.slice(url.indexOf(",") + 1);
    photoUrl.value = url;
  };
  img.onerror = () => {
    URL.revokeObjectURL(img.src);
    err.file = "Это не картинка или файл больше 5 МБ.";
  };
  img.src = URL.createObjectURL(file);
}
async function delPhoto() {
  if (await askDelete("Удалить фото?", "Вместо фото будет буква имени. Загрузить новое можно в любой момент.")) {
    photo.value = null;
    photoUrl.value = "";
  }
}

// ---- Telegram: пример сообщения о ближайшем имениннике из выбранных групп — как на бэке
// (scheduler/service/plan_dm.go: друзья/коллеги по галочкам, «Родные» — все люди календаря, кроме себя;
// у родственников подписи в скобках нет).
const tgPreview = computed(() => {
  if (!f.dmFriends && !f.dmColleagues && !f.dmRelatives) return null;
  const pool = [
    ...store.contacts.filter((x) => (x.kind === "friend" ? f.dmFriends : f.dmColleagues)),
    ...(f.dmRelatives ? store.people.filter((x) => x.id !== +me.value.person_id) : []),
  ];
  const c = pool.map((x) => ({ ...x, ...next(x.date) })).sort((a, b) => a.days - b.days)[0];
  if (!c) return [];
  const b = +f.dmBefore;
  const who = `${c.name}${c.noYear ? "" : " — " + yearsText(c.age)}${c.kind ? ` (${CIRCLE[c.kind]})` : ""}`;
  return [...(b ? [`⏰ Через ${b} ${plural(b, "день", "дня", "дней")} день рождения: ${who}`] : []), `🎂 Сегодня день рождения: ${who}${c.note ? "\nЗаметка: " + c.note : ""}`];
});

// ---- Telegram: привязка (решения 22, 28). Ссылка t.me/<бот>?start=<код> — код живёт 15 минут.
// Пока ждём нажатия Start, раз в 3 с спрашиваем /auth/me: привязалось → tg_linked.
const tgWait = ref(false);
const tgUrl = ref("");
const tgBusy = ref(false);
let tgTimer: ReturnType<typeof setInterval> | undefined;

function stopTgWait() {
  clearInterval(tgTimer);
  tgTimer = undefined;
  tgWait.value = false;
}
onBeforeUnmount(stopTgWait);

async function tgLink() {
  tgBusy.value = true;
  // окно открываем сразу по нажатию — открытое после ответа сервера браузер заблокирует как всплывающее
  const w = window.open("about:blank", "_blank");
  if (w) w.opener = null; // t.me не получит ссылку на нашу вкладку
  try {
    const r = await api<{ url: string; expires_at: string }>("POST", "/me/telegram", {});
    tgUrl.value = r.url;
    if (w) w.location.href = r.url;
    tgWait.value = true;
    const until = Date.parse(r.expires_at) || Date.now() + 15 * 60_000;
    clearInterval(tgTimer);
    tgTimer = setInterval(async () => {
      if (Date.now() > until) return stopTgWait();
      await loadSession().catch(() => {});
      if (session.me?.tg_linked) {
        stopTgWait();
        toast("Telegram подключён — бот прислал приветствие");
      }
    }, 3000);
  } catch (e) {
    w?.close();
    toast(commonError(e));
  } finally {
    tgBusy.value = false;
  }
}

async function tgUnlink() {
  if (!(await askDelete("Отключить Telegram?", "Бот перестанет писать вам в личку. Подключить снова можно в любой момент.", "Отключить"))) return;
  try {
    await api("DELETE", "/me/telegram");
    await loadSession();
    toast("Telegram отключён");
  } catch (e) {
    toast(commonError(e));
  }
}

// ---- Сохранить
function validate() {
  if (pp.value) {
    if (!f.last.trim()) err.last = "Укажите фамилию.";
    if (!f.first.trim()) err.first = "Укажите имя.";
    if (!f.date) err.date = "Выберите день, месяц и год (или «Не знаю»).";
  }
  const ph = phoneRest(f.phone);
  if (f.phone && ph.length !== 10) err.phone = "Номер неполный: нужно 10 цифр после +7.";
  const em = f.email.trim();
  if (em && !/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(em)) err.email = "Похоже, в почте опечатка: нужен вид name@mail.kz.";
  if (f.old || f.new1 || f.new2) {
    if (!f.old) err.old = "Введите текущий пароль, чтобы поменять его.";
    if (f.new1.length < 8) err.new1 = "Не короче 8 символов.";
    else if (f.new1 !== f.new2) err.new2 = "Пароли не совпадают.";
  }
}
function focusErr(): boolean {
  const order: [keyof typeof err, () => void][] = [
    ["last", () => lastEl.value?.focus()],
    ["first", () => firstEl.value?.focus()],
    ["date", () => dateEl.value?.focus()],
    ["phone", () => phoneEl.value?.focus()],
    ["email", () => emailEl.value?.focus()],
    ["old", () => oldEl.value?.focus()],
    ["new1", () => new1El.value?.focus()],
    ["new2", () => new2El.value?.focus()],
  ];
  const hit = order.find(([k]) => err[k]);
  hit?.[1]();
  return !!hit || !!err.file;
}

async function save() {
  clearErr();
  validate();
  if (focusErr()) return;
  busy.value = true;
  const pw = !!f.old;
  let stage = "profile";
  try {
    const body: Record<string, unknown> = {
      phone: f.phone,
      email: f.email.trim(),
      dm_time: f.dmTime,
      dm_days_before: +f.dmBefore,
      dm_friends: f.dmFriends,
      dm_colleagues: f.dmColleagues,
      dm_relatives: f.dmRelatives,
    };
    if (pp.value) {
      body.person = { last_name: f.last.trim(), first_name: f.first.trim(), middle_name: f.middle.trim(), birth_date: f.date, birth_year_known: !f.noYear };
      body.display_name = f.first.trim(); // как в макете: имя в шапке — имя из своей записи
    }
    let m = await api<IMeDTO>("PUT", "/me", body);

    stage = "photo";
    if (photo.value) {
      const r = await api<{ avatar_version: string }>("PUT", "/me/avatar", { data: photo.value });
      m = { ...m, avatar_version: r.avatar_version };
    } else if (photo.value === null) {
      await api("DELETE", "/me/avatar");
      m = { ...m, avatar_version: "0" };
    }
    session.me = m;

    stage = "password";
    if (pw) await changePassword(f.old, f.new1);

    if (pp.value) await loadAll().catch(() => {}); // своя запись в календаре могла поменяться
    toast(pw ? "Профиль сохранён, пароль изменён" : "Профиль сохранён");
    emit("close");
  } catch (e) {
    if (stage === "profile") {
      err.last = fieldError(e, "last_name");
      err.first = fieldError(e, "first_name");
      err.date = fieldError(e, "birth_date", { invalid: "Проверьте дату: год не раньше 1900 и не в будущем." });
      err.phone = fieldError(e, "phone", { invalid: "Номер неполный: нужно 10 цифр после +7." });
      err.email = fieldError(e, "email", { invalid: "Похоже, в почте опечатка: нужен вид name@mail.kz." });
    } else if (stage === "photo") {
      err.file = fieldError(e, "data", { invalid: "Это не картинка.", too_long: "Файл слишком большой." }) || commonError(e);
    } else {
      err.old = fieldError(e, "current_password", { invalid: "Неверный текущий пароль." });
      err.new1 = fieldError(e, "new_password");
      if (!err.old && !err.new1) err.old = commonError(e);
      // профиль и фото уже сохранены — пароль нет
      toast("Профиль сохранён, а пароль — нет: проверьте поля пароля");
    }
    if (!focusErr()) toast(e instanceof ApiError ? commonError(e) : "Не удалось сохранить. Попробуйте ещё раз.");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <AppDrawer id="profileDrawer" :open="open" labelledby="pfTitle" :vars="vars" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="pfTitle" class="display">Мой профиль</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form v-if="session.me" id="profileForm" class="drawer-body" novalidate @submit.prevent="save">
      <div class="pf-top">
        <div class="pf-ava">
          <div class="avatar">
            <img v-if="photoUrl" :src="photoUrl" alt="Ваше фото" />
            <template v-else>{{ initials(me.display_name) }}</template>
          </div>
          <button type="button" class="btn cam" aria-label="Загрузить фото" title="Загрузить фото" @click="fileEl?.click()"><svg class="i"><use href="#i-camera" /></svg></button>
          <input ref="fileEl" type="file" accept="image/*" hidden @change="pickPhoto" />
        </div>
        <div class="pf-meta">
          <b>{{ pp ? pp.name : me.display_name }}</b>
          <div class="tags">
            <span class="role-badge" :style="vars">{{ ROLE[me.role] }}</span>
            <span v-for="fid in pp?.fams ?? []" :key="fid" class="tag">Семья {{ famName(fid) }}</span>
          </div>
          <button v-if="photoUrl" type="button" class="link-btn" @click="delPhoto">Удалить фото</button>
          <div v-if="err.file" class="err-text">{{ err.file }}</div>
        </div>
      </div>
      <div class="ro">
        <div><small>Логин</small><b>{{ me.login }}</b></div>
        <div><small>Роль</small><b>{{ ROLE[me.role] }}</b></div>
      </div>
      <p class="hint" style="margin: -8px 0 16px">Логин и роль меняет администратор.</p>

      <div v-if="pp" class="pf-sec">
        <h3 class="display">Я в календаре</h3>
        <p class="hint">Если что-то записано неправильно — исправьте сами.</p>
        <div class="row2">
          <div class="field">
            <label for="pfLast">Фамилия</label>
            <input id="pfLast" ref="lastEl" v-model="f.last" :class="{ invalid: err.last }" autocomplete="family-name" maxlength="100" />
            <div v-if="err.last" class="err-text">{{ err.last }}</div>
          </div>
          <div class="field">
            <label for="pfFirst">Имя</label>
            <input id="pfFirst" ref="firstEl" v-model="f.first" :class="{ invalid: err.first }" autocomplete="given-name" maxlength="100" />
            <div v-if="err.first" class="err-text">{{ err.first }}</div>
          </div>
        </div>
        <div class="field">
          <label for="pfMiddle">Отчество</label>
          <input id="pfMiddle" v-model="f.middle" autocomplete="additional-name" placeholder="Необязательно" maxlength="100" />
        </div>
        <div class="field">
          <span class="label">Дата рождения</span>
          <DatePicker :key="openNo" ref="dateEl" v-model:date="f.date" v-model:no-year="f.noYear" :invalid="!!err.date" />
          <div v-if="err.date" class="err-text">{{ err.date }}</div>
        </div>
      </div>
      <p v-else class="hint" style="margin-bottom: 16px">
        Вы пока не связаны с записью в календаре — попросите администратора указать, кто вы, чтобы получить личное поздравление.
      </p>

      <div class="pf-sec">
        <h3 class="display">Контакты</h3>
        <div class="row2">
          <div class="field">
            <label for="pfPhone">Телефон</label>
            <input
              id="pfPhone"
              ref="phoneEl"
              :value="f.phone"
              :class="{ invalid: err.phone }"
              type="tel"
              inputmode="tel"
              autocomplete="tel"
              placeholder="+7 (7__) ___-__-__"
              @input="f.phone = onPhoneInput($event.target as HTMLInputElement)"
              @keydown="(e: KeyboardEvent) => { const v = onPhoneKey(e); if (v !== null) f.phone = v; }"
            />
            <div v-if="err.phone" class="err-text">{{ err.phone }}</div>
          </div>
          <div class="field">
            <label for="pfEmail">Почта</label>
            <input id="pfEmail" ref="emailEl" v-model="f.email" :class="{ invalid: err.email }" type="email" inputmode="email" autocomplete="email" placeholder="name@mail.kz" maxlength="254" />
            <div v-if="err.email" class="err-text">{{ err.email }}</div>
          </div>
        </div>
        <p class="hint" style="margin-top: -6px">Видят только администраторы. Необязательно.</p>
      </div>

      <div class="pf-sec tg-box">
        <h3 class="display">Напоминания в Telegram</h3>
        <div v-if="!me.tg_linked">
          <div v-if="me.tg_blocked" class="status err"><svg class="i"><use href="#i-alert" /></svg><span>Telegram отключён: бот не смог написать вам — возможно, его остановили в Telegram. Подключите снова.</span></div>
          <p class="hint">Бот напишет вам в личку о днях рождения друзей и коллег. Подключается один раз.</p>
          <button
            id="tgBtn"
            type="button"
            class="btn btn-primary"
            :disabled="!me.bot_enabled || tgBusy || tgWait"
            :title="me.bot_enabled ? '' : 'Бот не настроен'"
            @click="tgLink"
          ><svg class="i"><use href="#i-send" /></svg>Подключить Telegram</button>
          <p v-if="!me.bot_enabled" class="hint" style="margin-top: 10px">Бот не настроен — подключение появится, когда администратор подключит бота.</p>
          <p v-else-if="tgWait" id="tgWait" class="hint" style="margin-top: 10px">
            Ждём нажатия <b>Start</b> в Telegram… Ссылка действует 15 минут.
            Бот не открылся? <a :href="tgUrl" target="_blank" rel="noopener noreferrer">Открыть бота</a>
          </p>
        </div>
        <div v-else>
          <div class="status ok"><svg class="i"><use href="#i-check" /></svg><span>Подключено</span><button type="button" class="link-btn" @click="tgUnlink">Отключить</button></div>
          <span id="tgWhoLabel" class="label">О ком напоминать</span>
          <div class="chips" role="group" aria-labelledby="tgWhoLabel">
            <button type="button" class="chip" :style="colorVars('pink')" :aria-pressed="f.dmFriends" @click="f.dmFriends = !f.dmFriends"><svg class="i"><use href="#i-check" /></svg>Друзья</button>
            <button type="button" class="chip" :style="colorVars('blue')" :aria-pressed="f.dmColleagues" @click="f.dmColleagues = !f.dmColleagues"><svg class="i"><use href="#i-check" /></svg>Коллеги</button>
            <button type="button" class="chip" :style="colorVars('yellow')" :aria-pressed="f.dmRelatives" @click="f.dmRelatives = !f.dmRelatives"><svg class="i"><use href="#i-check" /></svg>Родные</button>
          </div>
          <div class="row2">
            <div class="field"><label for="tgTime">Во сколько</label><input id="tgTime" v-model="f.dmTime" type="time" /></div>
            <div class="field"><label for="tgBefore">Напомнить заранее</label><AppSelect id="tgBefore" v-model="f.dmBefore" :options="beforeOpts" /></div>
          </div>
          <div class="field">
            <span class="label">Так придёт сообщение</span>
            <p v-if="tgPreview === null" class="hint">Ничего не выбрано — бот писать не будет.</p>
            <div v-for="(t, i) in tgPreview ?? []" :key="i" class="bubble">{{ t }}</div>
          </div>
        </div>
      </div>

      <div class="pf-sec">
        <h3 class="display">Пароль</h3>
        <div class="field">
          <label for="pfOld">Текущий пароль</label>
          <PasswordInput id="pfOld" ref="oldEl" v-model="f.old" :class="{ invalid: err.old }" autocomplete="current-password" placeholder="Оставьте пустым, если не меняете" />
          <div v-if="err.old" class="err-text">{{ err.old }}</div>
        </div>
        <div class="row2">
          <div class="field">
            <label for="pfNew">Новый пароль</label>
            <PasswordInput id="pfNew" ref="new1El" v-model="f.new1" :class="{ invalid: err.new1 }" autocomplete="new-password" />
            <div v-if="err.new1" class="err-text">{{ err.new1 }}</div>
          </div>
          <div class="field">
            <label for="pfNew2">Ещё раз</label>
            <PasswordInput id="pfNew2" ref="new2El" v-model="f.new2" :class="{ invalid: err.new2 }" autocomplete="new-password" />
            <div v-if="err.new2" class="err-text">{{ err.new2 }}</div>
          </div>
        </div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" form="profileForm" type="submit" :disabled="busy">Сохранить</button>
    </div>
  </AppDrawer>
</template>
