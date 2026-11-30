import { useId, useState } from 'react'
import { CircleHelp, Layers3, Plus, ShoppingBag, X } from 'lucide-react'
import { api } from './api'
import { categories, formatPrice, isUUID, maxOrderNameLength, newUUID, normalizeOrderName } from './data'
import { CategoryIcon, Dialog, ErrorNotice, Field, ItemRow } from './ui'

const slots = ['CPU', 'VIDEO_CARD', 'MOTHERBOARD', 'RAM', 'SSD', 'HHD', 'PSU', 'CPU_COOLER', 'CASE', 'UNSPECIFIED']

export function BuildPanel({ items, onRemove, onDetails, onChoose, onCheckout, full }) {
  const total = items.reduce((sum, item) => sum + Math.round(item.price * 100), 0) / 100
  return (
    <section className={`build-panel ${full ? 'build-panel-full' : ''}`} aria-label="Ваша сборка">
      <div className="build-heading">
        <span className="build-mark"><Layers3 size={21} /></span>
        <div><h2>Ваша сборка</h2><p>Позиций выбрано · {items.length}</p></div>
      </div>
      <div className="build-slots">
        {slots.map((category) => {
          const selected = items.filter((item) => item.category === category)
          if (category === 'UNSPECIFIED' && !selected.length) return null
          if (selected.length) return selected.map((item) => <ItemRow key={item.uuid} item={item} onDetails={onDetails}>
            <button className="button icon-button quiet remove-item" type="button" aria-label={`Убрать ${item.name}`}
              onClick={() => onRemove(item.uuid)}><X size={16} /></button>
          </ItemRow>)
          return (
            <button type="button" key={category} className="slot" onClick={() => onChoose(category)}>
              <CategoryIcon category={category} size={17} />
              <span>{categories[category].single}</span>
              <Plus className="slot-plus" size={17} />
            </button>
          )
        })}
      </div>
      <div className="build-summary">
        <div className="total"><span>Предварительный итог</span><strong>{formatPrice(total)}</strong></div>
        <button className="button primary checkout-button" type="button" disabled={!items.length} onClick={onCheckout}>
          <ShoppingBag size={18} /> Оформить заказ
        </button>
        <p className="helper"><CircleHelp size={15} /> Итоговую цену рассчитает сервер.</p>
      </div>
    </section>
  )
}

export function Checkout({ items, buyer, setBuyer, onClose, onCreated }) {
  const [name, setName] = useState('')
  const [nameError, setNameError] = useState('')
  const [uuid, setUUID] = useState(buyer)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const nameDescriptionId = useId()
  const total = items.reduce((sum, item) => sum + Math.round(item.price * 100), 0) / 100

  async function submit(event) {
    event.preventDefault()
    if (busy) return
    setError('')
    const orderName = normalizeOrderName(name)
    if (!orderName) {
      setNameError(`Введите от 1 до ${maxOrderNameLength} символов без управляющих знаков.`)
      event.currentTarget.elements.namedItem('name').focus()
      return
    }
    const id = uuid.trim().toLowerCase()
    if (!isUUID(id)) {
      setError('Укажите UUID покупателя или сгенерируйте новый.')
      return
    }
    setBusy(true)
    try {
      const { uuid } = await api.createOrder({
        name: orderName,
        user_uuid: id,
        component_uuids: items.map((item) => item.uuid),
      })
      setBuyer(id)
      onCreated(uuid, orderName)
    } catch (error) {
      setError(error.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog title="Оформить заказ" onClose={onClose} busy={busy}>
      <form className="form-stack" onSubmit={submit}>
        <div className="checkout-items">{items.map((item) => <ItemRow key={item.uuid} item={item} />)}</div>
        <div className="total"><span>Предварительный итог</span><strong>{formatPrice(total)}</strong></div>
        <div className="field">
          <Field label="Название заказа"><input name="name" required placeholder="Рабочая сборка"
            aria-describedby={nameDescriptionId} aria-invalid={Boolean(nameError)} value={name}
            onChange={(event) => { setName(event.target.value); setNameError('') }} disabled={busy} /></Field>
          {nameError
            ? <p id={nameDescriptionId} className="field-hint danger-text" role="alert">{nameError}</p>
            : <p id={nameDescriptionId} className="field-hint muted">До {maxOrderNameLength} символов.</p>}
        </div>
        <Field label="UUID покупателя"><input required spellCheck={false} className="identifier"
          value={uuid} onChange={(event) => setUUID(event.target.value)} disabled={busy} /></Field>
        <div className="justify-between buyer-help">
          <p className="muted">Идентификатор используется при оплате заказа.</p>
          <button type="button" className="text-button accent-text" disabled={busy} onClick={() => setUUID(newUUID())}>Сгенерировать</button>
        </div>
        {error && <ErrorNotice message={error} />}
        <div className="dialog-actions">
          <button className="button secondary" type="button" onClick={onClose} disabled={busy}>Отмена</button>
          <button className="button primary" disabled={busy}>{busy ? 'Оформляем…' : 'Создать заказ'}</button>
        </div>
      </form>
    </Dialog>
  )
}
