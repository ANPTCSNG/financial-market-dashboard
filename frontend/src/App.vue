

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import * as echarts from 'echarts'

// Asset selection
const selectedAsset = ref('usd-thb')

const assets = {
  'usd-thb': {
    name: 'USD/THB',
    unit: 'THB per USD',
    source: 'Frankfurter API',
    historyUrl: '/api/v1/exchange/usd-thb/history',
  },
  wti: {
    name: 'WTI Crude Oil',
    unit: 'USD per barrel',
    source: 'U.S. EIA',
    historyUrl: '/api/v1/oil/wti/history',
  },
  brent: {
  name: 'Brent Crude Oil',
  unit: 'USD per barrel',
  source: 'U.S. EIA',
  historyUrl: '/api/v1/oil/brent/history',
  },
  gold: {
  name: 'Gold XAU/USD',
  unit: 'USD per troy ounce',
  source: 'XAUS',
  historyUrl: '/api/v1/gold/history',
  },
}

const asset = computed(() => assets[selectedAsset.value])

const latest = ref(null)
const history = ref([])
const loading = ref(false)
const error = ref('')

const from = ref('2026-11-01')
const to = ref('2026-11-20')

const chartElement = ref(null)
let chart = null
let resizeObserver = null
let requestId = 0

const latestRate = computed(() => latest.value?.value)

const priceChange = computed(() => {
  if (history.value.length < 2) return null

  const first = history.value[0].value
  const last = history.value[history.value.length - 1].value

  if (first === 0) return null

  return ((last - first) / first) * 100
})

function formatRate(value) {
  if (typeof value !== 'number') return '—'
  return value.toFixed(4)
}

async function loadData() {
  if (!from.value || !to.value || from.value > to.value) {
    error.value = 'Please select a valid date range.'
    return
  }

  const currentRequest = ++requestId
  const selected = selectedAsset.value

  loading.value = true
  error.value = ''

  try {
    const params = new URLSearchParams({
      from: from.value,
      to: to.value,
    })

    const historyUrl = assets[selected].historyUrl
    const historyResponse = await fetch(
      `${API_BASE_URL}${historyUrl}?${params}`
    )

    if (!historyResponse.ok) {
      throw new Error(
        `Market API returned HTTP ${historyResponse.status}`
      )
    }

    const historyJSON = await historyResponse.json()

    if (
      historyJSON.status !== 'success' ||
      !Array.isArray(historyJSON.data)
    ) {
      throw new Error('Invalid historical data response.')
    }

    const normalized = historyJSON.data
      .map(item => ({
        date: item.date,
        value: selected === 'usd-thb'
          ? item.rate
          : item.price,
      }))
      .filter(item =>
        typeof item.date === 'string' &&
        typeof item.value === 'number' &&
        Number.isFinite(item.value)
      )
      .sort((a, b) => a.date.localeCompare(b.date))

    let newLatest = null

    if (selected === 'usd-thb') {
      const response = await fetch(`${API_BASE_URL}/api/v1/exchange/usd-thb`)
      

      if (!response.ok) {
        throw new Error('Cannot load latest USD/THB rate.')
      }

      const result = await response.json()

      if (
        result.status !== 'success' ||
        typeof result.data?.rate !== 'number'
      ) {
        throw new Error('Invalid latest exchange rate.')
      }

      newLatest = {
        date: result.data.date,
        value: result.data.rate,
      }
    } else {
      // Latest observation in the selected period
      newLatest = normalized.length
        ? normalized[normalized.length - 1]
        : null
    }

    // Prevent older requests replacing newer selections
    if (currentRequest !== requestId) return

    history.value = normalized
    latest.value = newLatest

    drawChart()
  } catch (err) {
    if (currentRequest !== requestId) return

    history.value = []
    latest.value = null
    error.value = err.message || 'Something went wrong.'
    drawChart()
  } finally {
    if (currentRequest === requestId) {
      loading.value = false
    }
  }
}

function changeAsset() {
  loadData()
}

function drawChart() {
  if (!chartElement.value) return

  if (!chart) {
    chart = echarts.init(chartElement.value)
  }

  chart.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      valueFormatter: value =>
        Number(value).toFixed(4),
    },
    grid: {
      left: 65,
      right: 24,
      top: 28,
      bottom: 65,
    },
    xAxis: {
      type: 'category',
      data: history.value.map(item => item.date),
      axisLabel: { color: '#94a3b8' },
      axisLine: {
        lineStyle: { color: '#415066' },
      },
    },
    yAxis: {
      type: 'value',
      scale: true,
      name: asset.value.unit,
      nameTextStyle: { color: '#94a3b8' },
      axisLabel: { color: '#94a3b8' },
      splitLine: {
        lineStyle: { color: '#273547' },
      },
    },
    dataZoom: [
      { type: 'inside' },
      {
        type: 'slider',
        bottom: 12,
        height: 20,
        textStyle: { color: '#94a3b8' },
      },
    ],
    series: [{
      name: asset.value.name,
      type: 'line',
      showSymbol: false,
      smooth: false,
      lineStyle: {
        width: 2,
        color: '#e6b94f',
      },
      itemStyle: { color: '#e6b94f' },
      data: history.value.map(item => item.value),
    }],
  }, true)

  chart.resize()
}

onMounted(() => {
  resizeObserver = new ResizeObserver(
    () => chart?.resize()
  )

  if (chartElement.value) {
    resizeObserver.observe(chartElement.value)
  }

  loadData()
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  chart?.dispose()
  chart = null
})
const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL || ""
).replace(/\/$/, "")
</script>

<template>
  <div class="app">
    <aside class="sidebar">
      <div class="brand">◈ MarketLens</div>
      <div class="menu-heading">WORKSPACE</div>
      <div class="menu active">▣ Market Overview</div>
      <div class="menu disabled">◇ Gold (Coming Soon)</div>
      <div class="menu disabled">◇ Oil (Coming Soon)</div>
      <div class="menu disabled">◇ Stocks (Coming Soon)</div>
      <div class="sidebar-footer">Financial Data Dashboard</div>
    </aside>

    <main class="content">
      <header class="header">
        <div>
          <div class="eyebrow">MARKET INTELLIGENCE</div>
          <h1>Market Overview</h1>
          <p>Historical exchange rate monitoring</p>
        </div>
        <span class="status">● Historical Data</span>
      </header>
      <section class="asset-selector">
        <button
          :class="['asset-btn', { selected: selectedAsset === 'usd-thb' }]"
          @click="selectedAsset = 'usd-thb'; changeAsset()"
        >
          USD / THB
        </button>
        <button
          :class="['asset-btn', { selected: selectedAsset === 'brent' }]"
          @click="selectedAsset = 'brent'; changeAsset()"
        >
          Brent Crude Oil
        </button>

        <button
          :class="['asset-btn', { selected: selectedAsset === 'wti' }]"
          @click="selectedAsset = 'wti'; changeAsset()"
        >
          WTI Crude Oil
        </button>
        <button
          :class="['asset-btn', { selected: selectedAsset === 'gold' }]"
          @click="selectedAsset = 'gold'; changeAsset()"
        >
          Gold XAU/USD
        </button>
      </section>
      <section class="metrics">
        <div class="card metric">
          <div class="label">{{ asset.name }}</div>
          <div class="value">{{ formatRate(latestRate) }}</div>
          <div class="hint">
            {{ selectedAsset === 'usd-thb'
              ? 'Latest available reference rate'
              : 'Latest observation in selected period' }}
            · {{ asset.unit }}
          </div>        
        </div>

        <div class="card metric">
          <div class="label">Selected Period Change</div>
          <div
            class="value"
            :class="priceChange == null ? '' : priceChange >= 0 ? 'up' : 'down'"
          >
            {{ priceChange == null ? '—' :
              `${priceChange >= 0 ? '+' : ''}${priceChange.toFixed(2)}%` }}
          </div>
          <div class="hint">First to last available observation</div>
        </div>

        <div class="card metric">
          <div class="label">Historical Records</div>
          <div class="value">{{ history.length }}</div>
          <div class="hint">Observations in selected range</div>
        </div>
      </section>

      <section class="card chart-card">
        <div class="chart-header">
          <div>
            <h2>{{ asset.name }} Price History</h2>
            <p>{{ asset.unit }}</p>
          </div>

          <div class="filters">
            <label>
              From
              <input type="date" v-model="from" />
            </label>
            <label>
              To
              <input type="date" v-model="to" />
            </label>
            <button @click="loadData" :disabled="loading">
              {{ loading ? 'Loading...' : 'Refresh' }}
            </button>
          </div>
        </div>

        <div v-if="error" class="message error">{{ error }}</div>
        <div v-else-if="loading" class="message">Loading market data...</div>
        <div v-else-if="!history.length" class="message">
          No market data available in this date range.
        </div>

        <div ref="chartElement" class="chart"></div>
      </section>

        <footer>
          Source: {{ asset.source }}
          · Data date: {{ latest?.date || 'Unavailable' }}
          · Historical/reference data, not real-time quotes
        </footer>
    </main>
  </div>
</template>

<style>
* { box-sizing: border-box; }

body {
  margin: 0;
  font-family: Inter, Arial, sans-serif;
  background: #101923;
  color: #edf2f7;
}

.app { display: flex; min-height: 100vh; }

.sidebar {
  width: 235px;
  background: #151f2b;
  border-right: 1px solid #293749;
  padding: 28px 15px;
  display: flex;
  flex-direction: column;
}

.brand {
  color: #e6b94f;
  font-size: 22px;
  font-weight: 800;
  padding: 0 12px 40px;
}

.menu-heading {
  color: #79899c;
  font-size: 11px;
  padding: 0 12px 14px;
  letter-spacing: 2px;
}

.menu {
  padding: 14px 12px;
  border-radius: 8px;
  color: #9aacc0;
  font-size: 13px;
  margin-bottom: 5px;
}

.menu.active {
  background: #2d3948;
  color: #e6b94f;
}

.menu.disabled { opacity: 0.65; }

.sidebar-footer {
  margin-top: auto;
  color: #64748b;
  font-size: 11px;
  padding: 12px;
}

.content {
  flex: 1;
  min-width: 0;
  padding: 30px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 28px;
  gap: 12px;
}

.eyebrow {
  font-size: 11px;
  color: #e6b94f;
  letter-spacing: 2px;
}

h1 { margin: 8px 0; font-size: 28px; }
h2 { margin: 0 0 8px; font-size: 18px; }

p { margin: 0; color: #94a3b8; font-size: 13px; }

.status {
  color: #93e0b1;
  font-size: 12px;
  white-space: nowrap;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.card {
  background: #1b2837;
  border: 1px solid #2c3b4d;
  border-radius: 12px;
}

.metric { padding: 24px; }
.label { color: #a0b0c2; font-size: 13px; }
.value { font-size: 30px; font-weight: 700; margin: 12px 0; }
.hint { font-size: 12px; color: #7f91a6; }
.up { color: #72dbaa; }
.down { color: #f18c8c; }

.chart-card { padding: 24px; }

.chart-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
}

.filters {
  display: flex;
  gap: 10px;
  align-items: end;
  flex-wrap: wrap;
}

.filters label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  color: #a0b0c2;
  font-size: 12px;
}

input {
  background: #111b27;
  border: 1px solid #3b4b5d;
  padding: 9px;
  border-radius: 6px;
  color: white;
  color-scheme: dark;
}

button {
  background: #e6b94f;
  border: 0;
  border-radius: 6px;
  padding: 11px 18px;
  font-weight: 700;
  cursor: pointer;
}

button:disabled { opacity: 0.6; cursor: wait; }

.chart { width: 100%; height: 420px; }

.message {
  color: #a0b0c2;
  padding: 14px 0;
  font-size: 13px;
}

.error { color: #f18c8c; }

footer {
  margin-top: 20px;
  color: #8091a5;
  font-size: 12px;
}

@media (max-width: 950px) {
  .sidebar { display: none; }
  .metrics { grid-template-columns: 1fr; }
  .content { padding: 18px; }
  .header { flex-wrap: wrap; }
}

.asset-selector {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
}

.asset-btn {
  background: #1b2837;
  color: #a0b0c2;
  border: 1px solid #36475b;
  border-radius: 8px;
  padding: 12px 22px;
  font-size: 14px;
  cursor: pointer;
}

.asset-btn:hover {
  background: #304156;
  color: white;
}

.asset-btn.selected {
  background: #e6b94f;
  border-color: #e6b94f;
  color: #101923;
  font-weight: 700;
}

</style>
