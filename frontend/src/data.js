import { Box, CircuitBoard, Cpu, Fan, HardDrive, MemoryStick, Microchip, PcCase, Power } from 'lucide-react'

export const categories = {
  CPU: { label: 'Процессоры', single: 'Процессор', icon: Cpu },
  VIDEO_CARD: { label: 'Видеокарты', single: 'Видеокарта', icon: Microchip },
  MOTHERBOARD: { label: 'Материнские платы', single: 'Материнская плата', icon: CircuitBoard },
  RAM: { label: 'Оперативная память', single: 'Оперативная память', icon: MemoryStick },
  SSD: { label: 'SSD', single: 'SSD', icon: HardDrive },
  HHD: { label: 'Жёсткие диски', single: 'Жёсткий диск', icon: HardDrive },
  PSU: { label: 'Блоки питания', single: 'Блок питания', icon: Power },
  CPU_COOLER: { label: 'Охлаждение', single: 'Охлаждение', icon: Fan },
  CASE: { label: 'Корпуса', single: 'Корпус', icon: PcCase },
  UNSPECIFIED: { label: 'Другое', single: 'Компонент', icon: Box },
}

export const statuses = {
  EXPECT_PAYMENT: 'Ожидает оплаты',
  PAID: 'Оплачен',
  IN_PROGRESS: 'В сборке',
  COMPLETED: 'Готов',
  CANCELLED: 'Отменён',
}

export const methods = {
  CARD: 'Карта',
  SBP: 'СБП',
  CASH: 'Наличные',
}

const currency = new Intl.NumberFormat('ru-RU', {
  style: 'currency',
  currency: 'RUB',
  minimumFractionDigits: 0,
  maximumFractionDigits: 2,
})

export const formatPrice = (value) => currency.format(value ?? 0)
export const categoryInfo = (category) => categories[category] ?? categories.UNSPECIFIED
export const isUUID = (value) => /^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$/i.test(value)
export const listText = (value) => [...new Set(value.split(',').map((item) => item.trim()).filter(Boolean))]
export const escapeSearch = (value) => value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

export const maxOrderNameLength = 120

export function normalizeOrderName(value) {
  const normalized = value.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, '')
  return normalized && [...normalized].length <= maxOrderNameLength && !/\p{Cc}/u.test(normalized) ? normalized : ''
}

export function newUUID() {
  if (crypto.randomUUID) return crypto.randomUUID()
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6] & 15) | 64
  bytes[8] = (bytes[8] & 63) | 128
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join('-')
}
