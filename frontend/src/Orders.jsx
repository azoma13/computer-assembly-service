import { useCallback, useEffect, useState } from 'react'
import { Banknote, ClipboardList, CreditCard, Pencil, Receipt, RefreshCw, ScanLine, Search, Trash2, X } from 'lucide-react'
import { api } from './api'
import { formatPrice, isUUID, maxOrderNameLength, methods, normalizeOrderName, statuses } from './data'
import OrderEditor from './OrderEditor'
import { Dialog, ErrorNotice, Field, ItemRow, Loading, useLoad, useStoredState } from './ui'

const paymentIcons = { CARD: CreditCard, SBP: ScanLine, CASH: Banknote }
const resultDate = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'medium' })

function PaymentDialog({ order, rememberedMethod, onRemember, onClose, onPaid }) {
  const [method, setMethod] = useState(rememberedMethod || 'CARD')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(event) {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    onRemember(method)
    try {
      const { payment } = await api.payOrder(order.uuid, { user_uuid: order.user_uuid, method })
      onPaid(payment)
    } catch (error) {
      setError(`${error.message} Если платёж уже начали, выберите тот же способ при повторе.`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog title="Демонстрационная оплата" onClose={onClose} busy={busy}>
      <form className="form-stack" onSubmit={submit}>
        {order.name && <p className="order-reference"><strong>{order.name}</strong></p>}
        <p className="muted">Платёж записывается в заказе. Деньги не списываются.</p>
        <div className="total"><span>Сумма заказа</span><strong>{formatPrice(order.total_price)}</strong></div>
        <fieldset className="payment-methods" disabled={busy}>
          <legend>Способ оплаты</legend>
          {Object.entries(methods).map(([key, label]) => {
            const Icon = paymentIcons[key]
            return <label className={`payment-choice ${method === key ? 'active' : ''}`} key={key}>
              <Icon size={20} /><span>{label}</span><input name="method" type="radio" value={key}
                checked={method === key} onChange={() => setMethod(key)} />
            </label>
          })}
        </fieldset>
        {error && <ErrorNotice message={error} />}
        <div className="dialog-actions">
          <button className="button secondary" type="button" disabled={busy} onClick={onClose}>Отмена</button>
          <button className="button primary" disabled={busy}>{busy ? 'Подтверждаем…' : 'Подтвердить оплату'}</button>
        </div>
      </form>
    </Dialog>
  )
}

function DeleteOrder({ order, onClose, onDeleted }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function remove() {
    setBusy(true)
    setError('')
    try {
      await api.deleteOrder(order.uuid)
      onDeleted(order.uuid)
    } catch (error) {
      setError(error.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog title="Удалить заказ?" onClose={onClose} busy={busy}>
      <p className="order-reference">Заказ «{order.name || order.uuid}» будет удалён.</p>
      {error && <ErrorNotice message={error} />}
      <div className="dialog-actions">
        <button className="button secondary" type="button" onClick={onClose} disabled={busy}>Отмена</button>
        <button className="button danger" type="button" onClick={remove} disabled={busy}>{busy ? 'Удаляем…' : 'Удалить заказ'}</button>
      </div>
    </Dialog>
  )
}

function OrderDetails({ id, onDetails, onOpened, onDeleted, onNotice }) {
  const load = useCallback((signal) => api.order(id, signal), [id])
  const { data, error, retry } = useLoad(load)
  const [paymentMethods, setPaymentMethods] = useStoredState('payment-methods', {})
  const [dialog, setDialog] = useState('')
  const [confirmedPayment, setConfirmedPayment] = useState(null)
  const order = data && (confirmedPayment ? { ...data, status: 'PAID', payment: confirmedPayment } : data)

  useEffect(() => {
    if (data?.uuid) onOpened(data.uuid, data.name)
  }, [data?.uuid, data?.name, onOpened])

  function savePayment(payment) {
    setConfirmedPayment(payment)
    setPaymentMethods((values) => Object.fromEntries(Object.entries(values).filter(([key]) => key !== id)))
    setDialog('')
    onNotice('Оплата подтверждена.')
  }

  if (error) return <ErrorNotice message={error} retry={retry} />
  if (!order) return <Loading text="Загружаем заказ…" />

  const editable = order.status === 'EXPECT_PAYMENT' && !order.payment
  return (
    <section className="order-detail panel">
      <div className="order-detail-top">
        <div><h2>{order.name || 'Заказ'}</h2><p className="muted identifier">{order.uuid}</p></div>
        <span className={`status status-${order.status.toLowerCase()}`}>{statuses[order.status] ?? order.status}</span>
      </div>
      <section className="order-section">
        <div className="inline-heading">
          <h3>Состав заказа</h3>
          {editable && <button className="text-button accent-text" type="button" onClick={() => setDialog('edit')}><Pencil size={16} /> Изменить</button>}
        </div>
        {order.components.length
          ? <div>{order.components.map((item) => <ItemRow key={item.uuid} item={item} onDetails={onDetails} />)}</div>
          : <p className="muted">В каталоге нет комплектующих из этого заказа.</p>}
      </section>
      <section className="order-section">
        <dl className="detail-list">
          <div><dt>UUID покупателя</dt><dd className="identifier">{order.user_uuid}</dd></div>
          {order.payment && <>
            <div><dt>Способ оплаты</dt><dd>{methods[order.payment.method] ?? order.payment.method ?? '—'}</dd></div>
            <div><dt>Оплачено</dt><dd>{new Date(order.payment.payment_at).toLocaleString('ru-RU')}</dd></div>
            <div><dt>UUID транзакции</dt><dd className="identifier">{order.payment.transaction_uuid}</dd></div>
          </>}
        </dl>
      </section>
      <div className="order-section order-total">
        <div className="total"><span>Итого по заказу</span><strong>{formatPrice(order.total_price)}</strong></div>
        <div className="order-actions">
          <button type="button" className="button secondary" onClick={() => { setConfirmedPayment(null); retry() }}><RefreshCw size={16} /> Обновить</button>
          {editable && <>
            <button type="button" className="button secondary danger-text" onClick={() => setDialog('delete')}><Trash2 size={17} /> Удалить</button>
            <button type="button" className="button primary" onClick={() => setDialog('pay')}><CreditCard size={18} /> Оплатить</button>
          </>}
        </div>
      </div>
      {dialog === 'edit' && <OrderEditor order={order} onClose={() => setDialog('')} onSaved={(message) => {
        setDialog('')
        onNotice(message)
        retry()
      }} />}
      {dialog === 'pay' && <PaymentDialog order={order} onClose={() => setDialog('')} onPaid={savePayment}
        rememberedMethod={paymentMethods[id]} onRemember={(method) => setPaymentMethods((values) => ({ ...values, [id]: method }))} />}
      {dialog === 'delete' && <DeleteOrder order={order} onClose={() => setDialog('')} onDeleted={(uuid) => {
        setPaymentMethods((values) => Object.fromEntries(Object.entries(values).filter(([key]) => key !== id)))
        onDeleted(uuid)
      }} />}
    </section>
  )
}

function OrderSearchResults({ buyer, query, onPage }) {
  const load = useCallback((signal) => api.searchOrders(query.name, buyer, query.page, signal), [buyer, query])
  const { data, error, retry } = useLoad(load)
  const names = data?.orders.map(({ name }) => name) ?? []

  return (
    <section className="order-search-results panel" aria-labelledby="order-search-results">
      <h2 id="order-search-results">Результаты поиска</h2>
      {error && <ErrorNotice message={error} retry={retry} />}
      {!data && !error && <Loading text="Ищем заказы…" />}
      {data?.orders.length === 0 && <p className="muted">Заказы не найдены. Попробуйте другую часть названия.</p>}
      {!!data?.orders.length && <ul className="order-search-list">
        {data.orders.map((order) => <li key={order.uuid}>
          <a href={`#orders/${order.uuid}`} className="order-search-result">
            <div className="order-search-name">
              <strong>{order.name}</strong>
              <div className="order-search-meta muted">
                <time dateTime={order.created_at}>{resultDate.format(new Date(order.created_at))}</time>
                {names.indexOf(order.name) !== names.lastIndexOf(order.name) &&
                  <span className="identifier">{order.uuid.slice(-8)}</span>}
              </div>
            </div>
            <span className={`status status-${order.status.toLowerCase()}`}>{statuses[order.status] ?? order.status}</span>
            <strong className="order-search-price">{formatPrice(order.total_price)}</strong>
          </a>
        </li>)}
      </ul>}
      {(query.page > 1 || data?.has_more) && (
        <div className="pagination" aria-label="Страницы результатов">
          <button type="button" className="button secondary small" disabled={query.page === 1}
            onClick={() => onPage(query.page - 1)}>Назад</button>
          <span>Страница {query.page}</span>
          <button type="button" className="button secondary small" disabled={!data?.has_more}
            onClick={() => onPage(query.page + 1)}>Далее</button>
        </div>
      )}
    </section>
  )
}

export default function Orders({ id, buyer, history, onOpened, onDeleted, onForget, onDetails, onNotice }) {
  const [input, setInput] = useState('')
  const [query, setQuery] = useState(null)
  const [error, setError] = useState('')

  function lookup(event) {
    event.preventDefault()
    const name = normalizeOrderName(input)
    if (!name) {
      setError(`Введите от 1 до ${maxOrderNameLength} символов названия без управляющих знаков.`)
      return
    }
    setError('')
    setQuery({ name, page: 1 })
    if (id) window.location.hash = 'orders'
  }

  return (
    <>
      <div className="section-heading page-title">
        <div><h1>Заказы</h1><p>Найдите заказ по названию, измените состав или проверьте оплату.</p></div>
        {isUUID(id) && query && <a className="button secondary order-back-to-search" href="#orders">К результатам поиска</a>}
      </div>
      <div className="orders-layout">
        <aside className="panel order-sidebar">
          <form className="form-stack" role="search" aria-label="Поиск заказов" onSubmit={lookup}>
            <Field label="Название заказа"><input type="search"
              placeholder="Например, рабочая сборка" required value={input}
              onChange={(event) => {
                setInput(event.target.value)
                setError('')
                if (!event.target.value) setQuery(null)
              }} /></Field>
            {error && <ErrorNotice message={error} />}
            <button className="button primary"><Search size={17} /> Найти заказ</button>
          </form>
          <div className="form-divider" />
          <h2><ClipboardList size={20} /> Недавние заказы</h2>
          <p className="muted">Созданные и открытые в этом браузере.</p>
          {history.length ? <ul className="history-list">
            {history.map((entry) => {
              const { uuid, name } = typeof entry === 'string' ? { uuid: entry } : entry
              return <li key={uuid}>
                <a href={`#orders/${uuid}`} className={uuid === id ? 'active' : ''}
                  aria-current={uuid === id ? 'page' : undefined}>
                  {name && <strong>{name}</strong>}
                  {name !== `Заказ ${uuid}` && <span className="identifier">{uuid}</span>}
                </a>
                <button className="button icon-button quiet" type="button" aria-label={`Убрать ${name || uuid} из списка`}
                  onClick={() => onForget(uuid)}><X size={15} /></button>
              </li>
            })}
          </ul> : <p className="muted history-empty">Здесь пока нет заказов.</p>}
        </aside>
        {isUUID(id) && <OrderDetails key={id} id={id} onOpened={onOpened} onDeleted={onDeleted}
          onDetails={onDetails} onNotice={onNotice} />}
        {!id && query && <OrderSearchResults buyer={buyer} query={query} onPage={(page) => {
          setQuery((current) => ({ ...current, page }))
        }} />}
        {!isUUID(id) && (id || !query) && <div className="empty-state panel">
          <span className="empty-icon"><Receipt size={27} /></span>
          <h2>{id ? 'Некорректная ссылка на заказ' : 'Откройте заказ'}</h2>
          <p>Введите часть названия или выберите недавний заказ.</p>
        </div>}
      </div>
    </>
  )
}
