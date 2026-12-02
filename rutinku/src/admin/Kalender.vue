<script setup>
import { computed, onMounted, ref, watch } from "vue"
import { useRouter } from "vue-router"
import AdminTopbar from "./components/AdminTopbar.vue"
import { authFetch, isAuthRedirectError } from "../shared/auth"

const router = useRouter()
const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const weekdayLabels = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"]

const isLoadingCalendar = ref(false)
const calendarError = ref("")
const calendarItems = ref([])
const leadingBlanks = ref(0)
const daysInMonth = ref(30)
const todayDate = ref("")
const selectedDate = ref("")
const selectedMonth = ref("")

const toMonthKey = (date) => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, "0")
  return `${year}-${month}`
}

const parseMonthKey = (value) => {
  const [yearText, monthText] = String(value || "").split("-")
  const year = Number(yearText)
  const month = Number(monthText)
  if (!year || !month) return new Date()
  return new Date(year, month - 1, 1)
}

const currentMonthDate = computed(() => parseMonthKey(selectedMonth.value))

const currentMonthLabel = computed(() =>
  currentMonthDate.value.toLocaleDateString("id-ID", {
    month: "long",
    year: "numeric",
  }),
)

const itemsByDate = computed(() => {
  const map = new Map()
  for (const item of calendarItems.value) {
    const dateKey = String(item.scheduled_at || "").slice(0, 10)
    const bucket = map.get(dateKey) || []
    bucket.push(item)
    map.set(dateKey, bucket)
  }
  for (const bucket of map.values()) {
    bucket.sort((a, b) => a.scheduled_at.localeCompare(b.scheduled_at))
  }
  return map
})

const calendarCells = computed(() => {
  const cells = []
  for (let index = 0; index < leadingBlanks.value; index += 1) {
    cells.push({ empty: true, key: `empty-${index}` })
  }

  const todayKey = todayDate.value
  for (let day = 1; day <= daysInMonth.value; day += 1) {
    const dateKey = `${selectedMonth.value}-${String(day).padStart(2, "0")}`
    const events = itemsByDate.value.get(dateKey) || []
    cells.push({
      key: `day-${day}`,
      day,
      dateKey,
      events,
      firstEvent: events[0] || null,
      extraCount: Math.max(events.length - 1, 0),
      isToday: dateKey === todayKey,
      isSelected: dateKey === selectedDate.value,
      empty: false,
    })
  }

  return cells
})

const selectedDayItems = computed(() => itemsByDate.value.get(selectedDate.value) || [])

const selectedDayLabel = computed(() => {
  if (!selectedDate.value) return "-"
  const date = new Date(`${selectedDate.value}T00:00:00`)
  return date.toLocaleDateString("id-ID", {
    weekday: "long",
    day: "numeric",
    month: "long",
  })
})

const summaryLabel = computed(() => {
  if (calendarItems.value.length === 0) return "Belum ada agenda bulan ini"
  if (calendarItems.value.length === 1) return "1 agenda bulan ini"
  return `${calendarItems.value.length} agenda bulan ini`
})

const completedCount = computed(
  () => calendarItems.value.filter((item) => item.status === "DONE").length,
)

const publicCount = computed(
  () => calendarItems.value.filter((item) => item.type === "PUBLIC").length,
)

const selectDate = (dateKey) => {
  selectedDate.value = dateKey
}

const shiftMonth = async (offset) => {
  const next = new Date(currentMonthDate.value)
  next.setMonth(next.getMonth() + offset)
  selectedMonth.value = toMonthKey(next)
  await loadCalendar()
}

const loadCalendar = async () => {
  calendarError.value = ""

  isLoadingCalendar.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: `/api/tasks/calendar?month=${encodeURIComponent(selectedMonth.value)}`,
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat kalender.")
    }

    const payload = await response.json()
    calendarItems.value = Array.isArray(payload.items) ? payload.items : []
    leadingBlanks.value = Number(payload.leading_blanks || 0)
    daysInMonth.value = Number(payload.days_in_month || 30)
    todayDate.value = String(payload.today_date || "")
    selectedMonth.value = String(payload.month || selectedMonth.value)

    const preferredDate =
      selectedMonth.value === todayDate.value.slice(0, 7) && todayDate.value
        ? todayDate.value
        : ""

    if (preferredDate) {
      selectedDate.value = preferredDate
    } else if (!selectedDate.value.startsWith(`${selectedMonth.value}-`)) {
      const firstItemDate = calendarItems.value[0]?.scheduled_at?.slice(0, 10)
      selectedDate.value =
        firstItemDate || `${selectedMonth.value}-${String(1).padStart(2, "0")}`
    }
  } catch (err) {
    if (isAuthRedirectError(err)) return
    calendarError.value =
      err instanceof Error ? err.message : "Gagal memuat kalender."
  } finally {
    isLoadingCalendar.value = false
  }
}

onMounted(() => {
  selectedMonth.value = toMonthKey(new Date())
  loadCalendar()
})

watch(selectedMonth, (value) => {
  if (value && !selectedDate.value.startsWith(`${value}-`)) {
    selectedDate.value = `${value}-01`
  }
})
</script>

<template>
  <div class="calendar-shell">
    <AdminTopbar kicker="Kalender Rutinitas" :title="currentMonthLabel" />

    <main class="calendar-grid">
      <section class="calendar-card">
        <div class="calendar-toolbar">
          <div class="calendar-nav">
            <button class="btn btn-light btn-sm" type="button" @click="shiftMonth(-1)">
              Bulan Sebelumnya
            </button>
            <button class="btn btn-dark btn-sm" type="button">
              {{ currentMonthLabel }}
            </button>
            <button class="btn btn-light btn-sm" type="button" @click="shiftMonth(1)">
              Bulan Berikutnya
            </button>
          </div>
          <button class="btn btn-outline-dark btn-sm" type="button" @click="loadCalendar" :disabled="isLoadingCalendar">
            {{ isLoadingCalendar ? "Memuat..." : "Refresh" }}
          </button>
        </div>

        <p class="calendar-subtitle">{{ summaryLabel }}</p>
        <p v-if="calendarError" class="calendar-feedback error">{{ calendarError }}</p>
        <p v-else-if="isLoadingCalendar" class="calendar-feedback">Memuat agenda bulan ini...</p>

        <template v-else>
          <div class="calendar-weekdays">
            <span v-for="label in weekdayLabels" :key="label">{{ label }}</span>
          </div>

          <div class="calendar-days">
            <button
              v-for="cell in calendarCells"
              :key="cell.key"
              class="calendar-day"
              :class="{
                empty: cell.empty,
                today: cell.isToday,
                hasEvent: cell.events?.length,
                selected: cell.isSelected,
              }"
              :disabled="cell.empty"
              type="button"
              @click="!cell.empty && selectDate(cell.dateKey)"
            >
              <span v-if="!cell.empty" class="day-number">{{ cell.day }}</span>
              <div v-if="cell.firstEvent" class="day-event">
                <p class="event-title">{{ cell.firstEvent.title }}</p>
                <p class="event-time">{{ cell.firstEvent.time_label }}</p>
                <p v-if="cell.extraCount" class="event-extra">+{{ cell.extraCount }} lagi</p>
              </div>
            </button>
          </div>
        </template>
      </section>

      <section class="calendar-side">
        <div class="side-card">
          <h3>Agenda Terpilih</h3>
          <p class="side-date">{{ selectedDayLabel }}</p>

          <p v-if="selectedDayItems.length === 0" class="side-empty">
            Belum ada agenda pada tanggal ini.
          </p>

          <div
            v-for="item in selectedDayItems"
            :key="`${item.task_id}-${item.task_instance_id || item.id}`"
            class="side-item"
            :class="{ highlight: item.status === 'DONE' }"
          >
            <p class="side-title">{{ item.title }}</p>
            <p class="side-meta">{{ item.time_label }} • {{ item.status_label }}</p>
          </div>
        </div>

        <div class="side-card soft">
          <h3>Ringkasan Bulan Ini</h3>
          <ul class="summary-list">
            <li>
              <span>Total agenda</span>
              <strong>{{ calendarItems.length }}</strong>
            </li>
            <li>
              <span>Tugas selesai</span>
              <strong>{{ completedCount }}</strong>
            </li>
            <li>
              <span>Tugas publik</span>
              <strong>{{ publicCount }}</strong>
            </li>
          </ul>
          <button class="btn btn-dark btn-sm" type="button" @click="loadCalendar">
            Muat Ulang
          </button>
        </div>
      </section>
    </main>
  </div>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Baloo+2:wght@600;700&family=Nunito:wght@400;600;700&display=swap");

:global(body) {
  font-family: "Nunito", "Helvetica Neue", Arial, sans-serif;
  background: radial-gradient(circle at top, #fff6e5 0%, #f8f4ff 45%, #eef4ff 100%);
  color: #1b1c1f;
}

.calendar-shell {
  min-height: 100vh;
  padding: 32px 48px 64px;
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.calendar-grid {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: 24px;
}

.calendar-card {
  background: #ffffff;
  padding: 24px;
  border-radius: 28px;
  box-shadow: 0 20px 50px rgba(31, 36, 55, 0.08);
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.calendar-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.calendar-nav {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.calendar-subtitle {
  margin: 0;
  color: #6d7282;
  font-size: 0.95rem;
}

.calendar-feedback {
  margin: 0;
  padding: 14px;
  border-radius: 16px;
  background: #f9fafc;
  color: #5f6170;
}

.calendar-feedback.error {
  background: #ffe7e7;
  color: #b84141;
}

.calendar-weekdays {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  font-weight: 700;
  color: #8b8da6;
  text-align: center;
}

.calendar-days {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 12px;
}

.calendar-day {
  background: #f9fafc;
  border-radius: 18px;
  padding: 10px;
  min-height: 96px;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8px;
  border: none;
  text-align: left;
  cursor: pointer;
}

.calendar-day.empty {
  background: transparent;
  box-shadow: none;
  cursor: default;
}

.calendar-day.today {
  background: #ffe9d6;
  box-shadow: inset 0 0 0 2px #ffb070;
}

.calendar-day.selected {
  box-shadow: inset 0 0 0 2px #7f93ff;
}

.calendar-day.hasEvent {
  background: #f0f3ff;
}

.day-number {
  font-weight: 700;
  color: #2c2f45;
}

.day-event {
  background: #ffffff;
  border-radius: 12px;
  padding: 6px 8px;
  box-shadow: 0 8px 16px rgba(40, 44, 76, 0.08);
}

.event-title {
  margin: 0;
  font-size: 0.85rem;
  font-weight: 700;
}

.event-time,
.event-extra {
  margin: 2px 0 0;
  font-size: 0.75rem;
  color: #6d7282;
}

.calendar-side {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.side-card {
  background: #ffffff;
  padding: 20px 22px;
  border-radius: 24px;
  box-shadow: 0 14px 30px rgba(30, 34, 66, 0.08);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.side-card.soft {
  background: linear-gradient(150deg, #ffe7c7, #ffd8e8);
}

.side-card h3 {
  margin: 0;
  font-size: 1.2rem;
}

.side-date {
  margin: 0;
  font-size: 0.9rem;
  color: #6d7282;
}

.side-empty {
  margin: 0;
  color: #6d7282;
  background: #f9fafc;
  border-radius: 16px;
  padding: 12px;
}

.side-item {
  background: #f9fafc;
  padding: 12px;
  border-radius: 16px;
}

.side-item.highlight {
  background: #fff0dd;
}

.side-title {
  margin: 0;
  font-weight: 700;
}

.side-meta {
  margin: 4px 0 0;
  font-size: 0.85rem;
  color: #6d7282;
}

.summary-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: grid;
  gap: 10px;
}

.summary-list li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.9rem;
}

.btn {
  border: none;
  border-radius: 999px;
  padding: 10px 18px;
  font-weight: 700;
  font-size: 0.95rem;
  cursor: pointer;
}

.btn-sm {
  padding: 8px 12px;
  font-size: 0.85rem;
}

.btn-dark {
  background: #1f2230;
  color: #fff;
}

.btn-light {
  background: #f2f3ff;
  color: #3b3f57;
}

.btn-outline-dark {
  background: transparent;
  color: #2a2c38;
  border: 1px solid #d8daea;
}

@media (max-width: 960px) {
  .calendar-shell {
    padding: 24px;
  }

  .calendar-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 720px) {
  .calendar-days {
    gap: 8px;
  }

  .calendar-day {
    min-height: 88px;
    padding: 8px;
  }

  .calendar-toolbar {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
