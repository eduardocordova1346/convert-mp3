const base = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/$/, '')

async function request(path, options = {}) {
  const url = base ? `${base}${path}` : path
  const res = await fetch(url, {
    ...options,
    headers: { 'Content-Type': 'application/json', ...options.headers },
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const msg = data.error || res.statusText || 'Erro na requisição'
    throw new Error(msg)
  }
  return data
}

export function createBatch(urls) {
  return request('/batches', {
    method: 'POST',
    body: JSON.stringify({ urls }),
  })
}

export function getBatch(id) {
  return request(`/batches/${id}`)
}

export function getBatchJobs(batchId) {
  return request(`/batches/${batchId}/jobs`)
}

export function downloadUrl(jobId) {
  return base ? `${base}/jobs/${jobId}/download` : `/jobs/${jobId}/download`
}

export function batchZipUrl(batchId, name) {
  const n = encodeURIComponent(name || 'musicas')
  return base ? `${base}/batches/${batchId}/zip?name=${n}` : `/batches/${batchId}/zip?name=${n}`
}
