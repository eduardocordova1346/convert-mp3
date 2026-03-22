<template>
  <div class="root">
    <div class="water-bg">
      <div class="blob blob-1"></div>
      <div class="blob blob-2"></div>
      <div class="blob blob-3"></div>
      <div class="blob blob-4"></div>
      <div class="shimmer-overlay"></div>
    </div>
    <div class="container">
      <header class="header">
        <div class="logo-ring">
          <svg width="28" height="28" viewBox="0 0 24 24" fill="none">
            <path
              d="M12 3v10.55A4 4 0 1 0 14 17V7h4V3h-6z"
              fill="currentColor"
            />
          </svg>
        </div>
        <div>
          <h1>Convert<span class="accent">MP3</span></h1>
          <p class="subtitle">Converta e baixe em lote</p>
        </div>
      </header>
      <div class="card">
        <label class="field-label" for="urls">
          <svg
            width="14"
            height="14"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
            <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
          </svg>
          URLs do YouTube (uma por linha)
        </label>
        <textarea
          id="urls"
          v-model="urlsText"
          rows="6"
          class="textarea"
          placeholder="https://www.youtube.com/watch?v=...&#10;https://youtu.be/...&#10;https://www.youtube.com/playlist?list=..."
          :disabled="sending"
        />
        <div class="input-hints">
          <span class="hint">
            <svg
              width="11"
              height="11"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <rect x="3" y="3" width="7" height="7" />
              <rect x="14" y="3" width="7" height="7" />
              <rect x="14" y="14" width="7" height="7" />
              <rect x="3" y="14" width="7" height="7" />
            </svg>
            Playlists são expandidas automaticamente
          </span>
          <span class="hint">
            <svg
              width="11"
              height="11"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
            </svg>
            Máx. 1000 vídeos por playlist
          </span>
        </div>
        <div v-if="hasPlaylist" class="playlist-badge">
          <svg
            width="13"
            height="13"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <line x1="8" y1="6" x2="21" y2="6" />
            <line x1="8" y1="12" x2="21" y2="12" />
            <line x1="8" y1="18" x2="21" y2="18" />
            <line x1="3" y1="6" x2="3.01" y2="6" />
            <line x1="3" y1="12" x2="3.01" y2="12" />
            <line x1="3" y1="18" x2="3.01" y2="18" />
          </svg>
          Playlist detectada, os vídeos serão expandidos ao enviar
        </div>
        <button
          type="button"
          class="btn-primary"
          :class="{ loading: sending }"
          :disabled="sending"
          @click="submitBatch"
        >
          <span v-if="!sending" class="btn-inner">
            <svg
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <polyline points="23 7 13 17 8 12 1 19" />
              <polyline points="17 7 23 7 23 13" />
            </svg>
            Converter
          </span>
          <span v-else-if="expandingPlaylist" class="btn-inner">
            <span class="spinner"></span>
            Expandindo playlist…
          </span>
          <span v-else class="btn-inner">
            <span class="spinner"></span>
            Criando lote…
          </span>
        </button>
      </div>
      <div v-if="error" class="alert-error">
        <svg
          width="16"
          height="16"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <circle cx="12" cy="12" r="10" />
          <line x1="12" y1="8" x2="12" y2="12" />
          <line x1="12" y1="16" x2="12.01" y2="16" />
        </svg>
        {{ error }}
      </div>
      <div v-if="batch" class="card results-card">
        <div class="results-header">
          <div class="progress-info">
            <span class="progress-count">
              {{ doneCount }}<span class="progress-total">/{{ batch.total }}</span>
            </span>
            <span class="progress-label">concluídos</span>
            <span v-if="totalSizeLabel" class="progress-size">{{ totalSizeLabel }}</span>
            <span
              v-if="elapsedLabel"
              class="progress-timer"
              :class="{ 'timer-done': !isPending }"
            >
              <svg
                width="10"
                height="10"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              >
                <circle cx="12" cy="12" r="10" />
                <polyline points="12 6 12 12 16 14" />
              </svg>
              {{ elapsedLabel }}
            </span>
          </div>
          <div class="status-pills">
            <span v-if="batch.failed > 0" class="pill pill-error">
              {{ batch.failed }} falha{{ batch.failed > 1 ? 's' : '' }}
            </span>
            <span class="pill" :class="statusPillClass">{{ statusLabel }}</span>
          </div>
        </div>
        <div class="progress-bar-track">
          <div class="progress-bar-fill" :style="{ width: `${progressPct}%` }"></div>
        </div>
        <div v-if="doneCount > 1" class="dl-all-block">
          <div class="dl-mode-toggle">
            <button
              class="dl-mode-btn"
              :class="{ active: downloadMode === 'separate' }"
              @click="downloadMode = 'separate'"
            >
              <svg
                width="13"
                height="13"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              >
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
                <polyline points="7 10 12 15 17 10" />
                <line x1="12" y1="15" x2="12" y2="3" />
              </svg>
              Arquivos separados
            </button>
            <button
              class="dl-mode-btn"
              :class="{ active: downloadMode === 'zip' }"
              @click="downloadMode = 'zip'"
            >
              <svg
                width="13"
                height="13"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"
                />
              </svg>
              Pasta ZIP
            </button>
          </div>
          <button
            v-if="downloadMode === 'separate'"
            class="btn-download-all"
            @click="downloadAll"
          >
            <svg
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
              <polyline points="7 10 12 15 17 10" />
              <line x1="12" y1="15" x2="12" y2="3" />
            </svg>
            Baixar Tudo ({{ doneCount }} músicas)
          </button>
          <div v-else class="zip-row">
            <input
              v-model="zipName"
              class="zip-name-input"
              type="text"
              placeholder="Nome da pasta (ex: Minhas Músicas)"
              maxlength="120"
            />

            <button class="btn-download-all" @click="downloadZip">
              <svg
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
              >
                <path
                  d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"
                />
              </svg>
              Baixar ZIP ({{ doneCount }} músicas)
            </button>
          </div>
        </div>
        <ul class="job-list">
          <li
            v-for="job in jobs"
            :key="job.id"
            class="job-item"
            :class="`job-${job.status}`"
          >
            <div class="job-icon">
              <svg
                v-if="job.status === 'done'"
                width="14"
                height="14"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
              >
                <polyline points="20 6 9 17 4 12" />
              </svg>
              <svg
                v-else-if="job.status === 'failed'"
                width="14"
                height="14"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
              >
                <line x1="18" y1="6" x2="6" y2="18" />
                <line x1="6" y1="6" x2="18" y2="18" />
              </svg>
              <span v-else-if="job.status === 'processing'" class="spinner-sm"></span>
              <svg
                v-else
                width="14"
                height="14"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              >
                <circle cx="12" cy="12" r="10" />
                <polyline points="12 6 12 12 16 14" />
              </svg>
            </div>
            <span class="job-url">{{ job.title || job.url }}</span>
            <a
              v-if="job.status === 'done'"
              :href="downloadUrl(job.id)"
              class="btn-dl"
              download
            >
              <svg
                width="13"
                height="13"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
              >
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
                <polyline points="7 10 12 15 17 10" />
                <line x1="12" y1="15" x2="12" y2="3" />
              </svg>
              MP3
            </a>
            <span v-else-if="job.status === 'failed'" class="job-err-msg">
              {{ job.error || 'Falhou' }}
            </span>
            <span v-else class="job-status-badge">
              {{ job.status === 'processing' ? 'Convertendo…' : 'Na fila' }}
            </span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  batchZipUrl,
  createBatch,
  downloadUrl,
  getBatch,
  getBatchJobs,
} from './api'

const urlsText = ref('')
const sending = ref(false)
const expandingPlaylist = ref(false)
const lastBatchId = ref('')
const batch = ref(null)
const jobs = ref([])
const error = ref('')
const downloadMode = ref('separate')
const zipName = ref('')
const startTime = ref(null)
const elapsed = ref(0)

let timerInterval = null
let pollTimer = null

function parseUrls(text) {
  return text
    .trim()
    .split(/\n/)
    .map((line) => line.trim())
    .filter(Boolean)
}

function formatElapsed(seconds) {
  if (seconds < 60) {
    return `${seconds}s`
  }

  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const remainingSeconds = seconds % 60

  if (hours > 0) {
    return `${hours}:${String(minutes).padStart(2, '0')}:${String(remainingSeconds).padStart(2, '0')}`
  }

  return `${minutes}m ${remainingSeconds}s`
}

function isPlaylistUrl(rawValue) {
  try {
    const normalizedUrl = rawValue.startsWith('http')
      ? rawValue
      : `https://${rawValue}`

    const parsedUrl = new URL(normalizedUrl)

    if (!parsedUrl.hostname.includes('youtube.com')) {
      return false
    }

    return Boolean(parsedUrl.searchParams.get('list'))
  } catch {
    return false
  }
}

function startTimer() {
  stopTimer()
  startTime.value = Date.now()
  elapsed.value = 0

  timerInterval = window.setInterval(() => {
    elapsed.value = Math.floor((Date.now() - startTime.value) / 1000)
  }, 1000)
}

function stopTimer() {
  if (!timerInterval) {
    return
  }

  window.clearInterval(timerInterval)
  timerInterval = null
}

function stopPolling() {
  if (!pollTimer) {
    return
  }

  window.clearInterval(pollTimer)
  pollTimer = null
}

const parsedUrls = computed(() => parseUrls(urlsText.value))

const hasPlaylist = computed(() =>
  parsedUrls.value.some((url) => isPlaylistUrl(url)),
)

const doneCount = computed(() =>
  jobs.value.filter((job) => job.status === 'done').length,
)

const progressPct = computed(() => {
  if (!batch.value?.total) {
    return 0
  }

  return Math.round((doneCount.value / batch.value.total) * 100)
})

const totalSizeLabel = computed(() => {
  const bytes = jobs.value.reduce((sum, job) => sum + (job.size_bytes || 0), 0)

  if (bytes === 0) {
    return ''
  }

  if (bytes >= 1e9) {
    return `~${(bytes / 1e9).toFixed(2)} GB`
  }

  if (bytes >= 1e6) {
    return `~${(bytes / 1e6).toFixed(1)} MB`
  }

  return `~${(bytes / 1e3).toFixed(0)} KB`
})

const elapsedLabel = computed(() =>
  elapsed.value > 0 ? formatElapsed(elapsed.value) : '',
)

const statusLabel = computed(() => {
  if (!batch.value) {
    return ''
  }

  if (batch.value.status === 'done') {
    return 'Concluído'
  }

  if (batch.value.status === 'processing') {
    return 'Processando'
  }

  if (batch.value.status === 'pending') {
    return 'Na fila'
  }

  return batch.value.status
})

const statusPillClass = computed(() => {
  if (!batch.value) {
    return ''
  }

  if (batch.value.status === 'done') {
    return 'pill-done'
  }

  if (batch.value.status === 'processing') {
    return 'pill-processing'
  }

  return 'pill-pending'
})

const isPending = computed(() => {
  if (!batch.value) {
    return false
  }

  return ['pending', 'processing'].includes(batch.value.status)
})

async function loadBatchStatus() {
  if (!lastBatchId.value) {
    return
  }

  error.value = ''

  try {
    batch.value = await getBatch(lastBatchId.value)
    jobs.value = await getBatchJobs(lastBatchId.value)
  } catch (caughtError) {
    error.value = caughtError.message || 'Erro ao buscar status.'
  }
}

async function submitBatch() {
  error.value = ''

  if (parsedUrls.value.length === 0) {
    error.value = 'Informe ao menos uma URL.'
    return
  }

  sending.value = true
  expandingPlaylist.value = parsedUrls.value.some((url) => isPlaylistUrl(url))
  batch.value = null
  jobs.value = []
  elapsed.value = 0
  startTime.value = null

  try {
    const data = await createBatch(parsedUrls.value)

    startTimer()
    expandingPlaylist.value = false
    lastBatchId.value = data.id
    batch.value = data
    jobs.value = await getBatchJobs(data.id)
  } catch (caughtError) {
    error.value = caughtError.message || 'Erro ao criar lote.'
  } finally {
    sending.value = false
    expandingPlaylist.value = false
  }
}

function downloadAll() {
  const completedJobs = jobs.value.filter((job) => job.status === 'done')

  completedJobs.forEach((job, index) => {
    window.setTimeout(() => {
      const anchor = document.createElement('a')
      anchor.href = downloadUrl(job.id)
      anchor.download = ''
      document.body.appendChild(anchor)
      anchor.click()
      document.body.removeChild(anchor)
    }, index * 600)
  })
}

function downloadZip() {
  const fileName = zipName.value.trim() || 'musicas'
  window.location.href = batchZipUrl(lastBatchId.value, fileName)
}

watch(isPending, (pending) => {
  if (!pending && startTime.value) {
    stopTimer()
  }
})

watch([lastBatchId, isPending], () => {
  stopPolling()

  if (!lastBatchId.value || !isPending.value) {
    return
  }

  pollTimer = window.setInterval(loadBatchStatus, 3000)
})

onBeforeUnmount(() => {
  stopTimer()
  stopPolling()
})
</script>
