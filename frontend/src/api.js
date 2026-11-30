const base = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '') + '/api/v1'

// The HTTP gateway returns Russian category names and accepts their protobuf aliases.
const categoryNames = {
  CPU: 'Процессор',
  VIDEO_CARD: 'Видеокарта',
  MOTHERBOARD: 'Материнская плата',
  RAM: 'Оперативная память',
  SSD: 'SSD',
  HHD: 'HDD',
  PSU: 'Блок питания',
  CPU_COOLER: 'Кулер для процессора',
  CASE: 'Корпус',
  UNSPECIFIED: 'Не указано',
}
const categoryKeys = Object.fromEntries(Object.entries(categoryNames).map(([key, name]) => [name, key]))
const fromComponent = (item) => ({ ...item, category: categoryKeys[item.category] ?? item.category })
const toComponent = (item) => item.category ? { ...item, category: categoryNames[item.category] ?? item.category } : item

function encodeBody(value) {
  if (typeof value === 'bigint') return value.toString()
  if (Array.isArray(value)) return `[${value.map(encodeBody).join(',')}]`
  if (value && typeof value === 'object') {
    return `{${Object.entries(value).map(([key, item]) => `${JSON.stringify(key)}:${encodeBody(item)}`).join(',')}}`
  }
  return JSON.stringify(value)
}

function decodeBody(value) {
  // Keep int64 metadata exact. Match quoted strings as complete tokens first.
  return JSON.parse(value.replace(/"(?:[^"\\]|\\[\s\S])*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g, (token) => {
    if (/^-?\d{16,}$/.test(token) && !Number.isSafeInteger(Number(token))) return JSON.stringify(token)
    return token
  }))
}

const errors = {
  'invalid component request': 'Проверьте поля комплектующего.',
  'failed to get component list': 'Не удалось загрузить каталог.',
  'failed to get component by uuid': 'Не удалось найти комплектующее по этому UUID.',
  'failed to create new order': 'Не удалось оформить заказ. Проверьте, доступны ли выбранные позиции.',
  'failed to get order by uuid': 'Не удалось найти заказ по этому UUID.',
  'failed to search orders by name': 'Не удалось найти заказы. Попробуйте ещё раз.',
  'failed to update order by uuid': 'Не удалось изменить состав. Проверьте наличие позиций и статус заказа.',
  'failed to delete order by uuid': 'Не удалось удалить заказ. Проверьте его статус и наличие незавершённого платежа.',
  'failed to delete component by uuid': 'Не удалось удалить комплектующее.',
  'failed to pay order': 'Не удалось подтвердить оплату. Повторите запрос с тем же способом.',
  'order state conflict': 'Состояние заказа изменилось или выбрана другая оплата. Обновите заказ и проверьте способ платежа.',
  'component service unavailable': 'Сервис каталога недоступен.',
  'order not found': 'Заказ не найден.',
  'component not found': 'Комплектующее не найдено.',
  'minimum price exceeds maximum price': 'Минимальная цена превышает максимальную.',
}

async function request(path, { method = 'GET', body, signal } = {}) {
  const timeout = AbortSignal.timeout(15_000)
  try {
    const response = await fetch(base + path, {
      method,
      signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
      headers: body === undefined ? { Accept: 'application/json' } : {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: body === undefined ? undefined : encodeBody(body),
      cache: 'no-store',
    })

    if (response.status === 204) return undefined
    const text = await response.text()
    let data = null
    try {
      data = decodeBody(text)
    } catch {
      // Proxy and gateway errors can contain a plain-text response.
    }
    if (!response.ok || ['Error', 'NotFound', 'BadRequest', 'AlreadyExists'].includes(data?.status)) {
      const message = data?.error && (errors[data.error] || data.error)
      throw new Error([message || `Сбой при обращении к API (HTTP ${response.status}).`, data?.message]
        .filter(Boolean).join(' '))
    }
    if (data === null) throw new Error('Сервер вернул ответ в неожиданном формате.')
    return data
  } catch (error) {
    if (signal?.aborted) throw error
    if (timeout.aborted) throw new Error('Сервер не ответил вовремя. Проверьте состояние операции перед повтором.')
    if (error instanceof TypeError) throw new Error('Не удалось подключиться к API. Проверьте, запущен ли бэкенд.')
    throw error
  }
}

const itemPath = (resource, id) => `/${resource}/${encodeURIComponent(id)}`

export const api = {
  async listComponents(filters, signal) {
    const params = new URLSearchParams()
    for (const [key, value] of Object.entries(filters)) {
      const queryValue = key === 'categories'
        ? value.map((category) => categoryNames[category] ?? category).join(',')
        : Array.isArray(value) ? value.join(',') : value
      if (queryValue !== '' && queryValue != null) params.set(key, queryValue)
    }
    const items = await request(`/components?${params}`, { signal })
    return items.map(fromComponent)
  },
  component: async (id, signal) => fromComponent(await request(itemPath('components', id), { signal })),
  createComponent: (body) => request('/components/create', { method: 'POST', body: toComponent(body) }),
  updateComponent: (id, body) => request(itemPath('components', id), { method: 'PATCH', body: toComponent(body) }),
  deleteComponent: (id) => request(itemPath('components', id), { method: 'DELETE' }),
  searchOrders(name, buyer, page, signal) {
    const params = new URLSearchParams({ name, user_uuid: buyer, page })
    return request(`/orders?${params}`, { signal })
  },
  async order(id, signal) {
    const order = await request(itemPath('orders', id), { signal })
    return { ...order, components: (order.components ?? []).map(fromComponent) }
  },
  createOrder: (body) => request('/orders/create', { method: 'POST', body }),
  updateOrder: (id, body) => request(itemPath('orders', id), { method: 'PATCH', body }),
  deleteOrder: (id) => request(itemPath('orders', id), { method: 'DELETE' }),
  payOrder: (id, body) => request(`${itemPath('orders', id)}/pay_order`, { method: 'POST', body }),
}
