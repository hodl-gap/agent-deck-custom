import { html } from 'htm/preact'
import { useEffect, useState } from 'preact/hooks'
import { apiFetch } from '../api.js'

function formatDate(value) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? String(value) : date.toLocaleString()
}

function formatIngestedDate(value) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? String(value) : date.toLocaleDateString()
}

function formatPrice(price) {
  if (!price) return '—'
  return `${new Intl.NumberFormat(undefined, { maximumFractionDigits: 8 }).format(price.amount)} ${price.currency}`
}

export function InvestmentDashboardPane() {
  const [state, setState] = useState({ loading: true, investments: [], error: '' })

  useEffect(() => {
    let active = true
    apiFetch('GET', '/api/investment-dashboard')
      .then(data => {
        if (active) setState({ loading: false, investments: data.investments || [], error: '' })
      })
      .catch(error => {
        if (active) setState({ loading: false, investments: [], error: error.message || 'Dashboard data unavailable' })
      })
    return () => { active = false }
  }, [])

  return html`
    <div class="investment-dashboard" data-testid="investment-dashboard-pane">
      <div class="investment-dashboard-note">
        Prices are snapshots. Automatic quote refresh is off; every current price must include its provider and as-of time.
      </div>
      ${state.error && html`<div class="investment-dashboard-error" role="alert">${state.error}</div>`}
      ${state.loading && html`<div class="investment-dashboard-empty">Loading…</div>`}
      ${!state.loading && !state.error && html`
        <div class="investment-table-wrap">
          <table class="investment-table">
            <thead><tr>
              <th>Investment</th><th>Instrument</th><th>Thesis</th><th>Ingested date</th>
              <th>Price at ingestion</th><th>Price now</th><th>Source</th>
            </tr></thead>
            <tbody>
              ${state.investments.map(item => html`<tr key=${item.id}>
                <td>${item.investment}</td>
                <td class="mono">${item.instrument}</td>
                <td class="thesis">${item.thesis}</td>
                <td>${formatIngestedDate(item.ingested_at)}</td>
                <td class="mono">${formatPrice(item.ingestion_price)}</td>
                <td class="mono">
                  ${formatPrice(item.current_quote)}
                  ${item.current_quote && html`<span class="quote-asof">as of ${formatDate(item.current_quote.as_of)} · ${item.current_quote.provider}</span>`}
                </td>
                <td class="mono">${item.source?.ref || '—'}</td>
              </tr>`)}
            </tbody>
          </table>
          ${state.investments.length === 0 && html`<div class="investment-dashboard-empty">No investments ingested.</div>`}
        </div>
      `}
    </div>
  `
}
