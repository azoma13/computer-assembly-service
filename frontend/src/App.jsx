import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Boxes, Check, Cpu, Grid2X2, Layers3, Receipt, Settings2, ShoppingBag, X } from 'lucide-react'
import { BuildPanel, Checkout } from './Build'
import Catalog from './Catalog'
import { ComponentModal } from './Components'
import { newUUID } from './data'
import Orders from './Orders'
import { useStoredState } from './ui'

const navigation = [
  { page: 'catalog', label: 'Каталог', icon: Grid2X2 },
  { page: 'build', label: 'Моя сборка', icon: Layers3 },
  { page: 'orders', label: 'Заказы', icon: Receipt },
]

const orderUUID = (entry) => typeof entry === 'string' ? entry : entry.uuid

function readRoute() {
  const [page, value = ''] = window.location.hash.slice(1).split('/')
  if (page === 'orders') return { page, id: value.toLowerCase() }
  if (page === 'build' || page === 'manage') return { page }
  return { page: 'catalog' }
}

function Header({ page, itemCount }) {
  return (
    <header className="app-header">
      <div className="header-inner">
        <a className="brand" href="#catalog" aria-label="BuildLab, главная">
          <span className="brand-mark"><Cpu size={23} strokeWidth={2} /></span>
          <span>Build<span className="brand-accent">Lab</span></span>
        </a>
        <nav className="navigation" aria-label="Основное меню">
          {navigation.map(({ page: key, label, icon: Icon }) => (
            <a key={key} href={`#${key}`} aria-current={page === key ? 'page' : undefined}>
              <Icon size={17} /><span>{label}</span>
              {key === 'build' && itemCount > 0 && <span className="nav-count">{itemCount}</span>}
            </a>
          ))}
        </nav>
        <a className="button secondary admin-link" href="#manage" aria-current={page === 'manage' ? 'page' : undefined}>
          <Settings2 size={17} /> <span>Управление</span>
        </a>
      </div>
    </header>
  )
}

function Hero({ onBrowse }) {
  return (
    <section className="hero">
      <div className="hero-copy">
        <p className="eyebrow"><Boxes size={16} /> Конфигуратор ПК</p>
        <h1>Соберите ПК<br /><span>под свои задачи</span></h1>
        <p className="hero-description">Выберите комплектующие, соберите конфигурацию и оформите заказ.</p>
        <button type="button" className="button primary" onClick={onBrowse}>
          <Grid2X2 size={17} /> Выбрать комплектующие
        </button>
      </div>
    </section>
  )
}

const cartSummary = ({ uuid, name, category, price }) => ({ uuid, name, category, price })

export default function App() {
  const [route, setRoute] = useState(readRoute)
  const [category, setCategory] = useState('')
  const [adminCategory, setAdminCategory] = useState('')
  const [cart, setCart] = useStoredState('cart', [])
  const [buyer, setBuyer] = useStoredState('buyer', newUUID)
  const [history, setHistory] = useStoredState('orders', [])
  const [revision, setRevision] = useState(0)
  const [modal, setModal] = useState(null)
  const [notice, setNotice] = useState('')
  const scrollToCatalog = useRef(false)

  useEffect(() => {
    function updateRoute() {
      setRoute(readRoute())
    }
    window.addEventListener('hashchange', updateRoute)
    return () => window.removeEventListener('hashchange', updateRoute)
  }, [])

  useLayoutEffect(() => {
    if (route.page === 'catalog' && scrollToCatalog.current) {
      scrollToCatalog.current = false
      document.getElementById('catalog-content')?.scrollIntoView()
      return
    }
    window.scrollTo(0, 0)
  }, [route.page, route.id])

  useEffect(() => {
    if (!notice) return
    const timer = setTimeout(() => setNotice(''), 4000)
    return () => clearTimeout(timer)
  }, [notice])

  const rememberOrder = useCallback((id, name) => {
    setHistory((values) => {
      const previous = values.find((entry) => orderUUID(entry) === id)
      const label = name || previous?.name || ''
      if (values[0]?.uuid === id && values[0].name === label) return values
      return [{ uuid: id, name: label }, ...values.filter((entry) => orderUUID(entry) !== id)]
    })
  }, [setHistory])

  function forgetOrder(id) {
    setHistory((values) => values.filter((entry) => orderUUID(entry) !== id))
  }

  function goToCatalog(key = '') {
    setCategory(key)
    if (route.page === 'catalog') document.getElementById('catalog-content')?.scrollIntoView({ behavior: 'smooth' })
    else {
      scrollToCatalog.current = true
      window.location.hash = 'catalog'
    }
  }

  function togglePart(item) {
    setCart((items) => items.some(({ uuid }) => uuid === item.uuid)
      ? items.filter(({ uuid }) => uuid !== item.uuid)
      : [...items, cartSummary(item)])
  }

  function removePart(id) {
    setCart((items) => items.filter(({ uuid }) => uuid !== id))
  }

  function savedComponent(item, message) {
    if (item.name) setCart((items) => items.map((selected) => selected.uuid === item.uuid ? cartSummary(item) : selected))
    setRevision((value) => value + 1)
    setModal(null)
    setNotice(message)
  }

  function deletedComponent(id) {
    removePart(id)
    setRevision((value) => value + 1)
    setModal(null)
    setNotice('Комплектующее удалено.')
  }

  function createdOrder(id, name) {
    rememberOrder(id, name)
    setCart([])
    setModal(null)
    setNotice('Заказ создан.')
    window.location.hash = `orders/${id}`
  }

  const showDetails = (id) => setModal({ type: 'component', id, managed: route.page === 'manage' })
  const buildProps = {
    items: cart,
    onRemove: removePart,
    onDetails: showDetails,
    onChoose: goToCatalog,
    onCheckout: () => setModal({ type: 'checkout' }),
  }

  return (
    <>
      <a href="#main-content" className="skip-link" onClick={(event) => {
        event.preventDefault()
        document.getElementById('main-content')?.focus()
      }}>К основному содержанию</a>
      <Header page={route.page} itemCount={cart.length} />
      <main id="main-content" className="page-container" tabIndex={-1}>
        {route.page === 'catalog' && <>
          <Hero onBrowse={() => goToCatalog(category)} />
          <div className="workbench" id="catalog-content">
            <Catalog category={category} setCategory={setCategory} cart={cart} onToggle={togglePart}
              onDetails={showDetails} revision={revision} />
            <aside className="build-sidebar"><BuildPanel {...buildProps} /></aside>
          </div>
        </>}
        {route.page === 'manage' && <Catalog managed category={adminCategory} setCategory={setAdminCategory}
          cart={cart} onDetails={showDetails} onCreate={() => setModal({ type: 'create' })} revision={revision} />}
        {route.page === 'build' && <>
          <div className="section-heading page-title">
            <div><h1>Моя сборка</h1><p>Проверьте комплектующие перед оформлением заказа.</p></div>
            <button className="button secondary" type="button" onClick={() => goToCatalog()}><Grid2X2 size={17} /> К каталогу</button>
          </div>
          <div className="build-page">
            <BuildPanel {...buildProps} full />
            {!cart.length && <div className="empty-state panel">
              <span className="empty-icon"><ShoppingBag size={27} /></span>
              <h2>Сборка пока пуста</h2>
              <p>Выберите категорию в сборке или перейдите к полному каталогу.</p>
              <button className="button primary" type="button" onClick={() => goToCatalog()}>Выбрать комплектующие</button>
            </div>}
          </div>
        </>}
        {route.page === 'orders' && <Orders id={route.id} buyer={buyer} history={history} onOpened={rememberOrder}
          onDetails={showDetails} onForget={forgetOrder} onNotice={setNotice} onDeleted={(uuid) => {
            forgetOrder(uuid)
            setNotice('Заказ удалён.')
            window.location.hash = 'orders'
          }} />}
      </main>
      {modal?.type === 'checkout' && <Checkout items={cart} buyer={buyer} setBuyer={setBuyer}
        onClose={() => setModal(null)} onCreated={createdOrder} />}
      {modal && modal.type !== 'checkout' && <ComponentModal key={modal.id ?? modal.type} modal={modal}
        selected={cart.some(({ uuid }) => uuid === modal.id)} onToggle={togglePart}
        onClose={() => setModal(null)} onSaved={savedComponent} onDeleted={deletedComponent} />}
      {notice && <div className="toast" role="status"><Check size={20} /><span>{notice}</span>
        <button className="button icon-button quiet" type="button" aria-label="Скрыть уведомление" onClick={() => setNotice('')}><X size={17} /></button>
      </div>}
    </>
  )
}
