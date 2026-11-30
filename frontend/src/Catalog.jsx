import { useCallback, useEffect, useState } from 'react'
import { Boxes, Check, ChevronLeft, ChevronRight, Grid2X2, PackageOpen, Plus, Search, SlidersHorizontal } from 'lucide-react'
import { api } from './api'
import { CatalogFilters, componentFilterParams, emptyFilters } from './CatalogFilters'
import { categories, categoryInfo, formatPrice } from './data'
import { CategoryIcon, ErrorNotice, Loading, useLoad } from './ui'

const pageSize = 12
const quickCategories = ['CPU', 'VIDEO_CARD', 'MOTHERBOARD', 'RAM', 'SSD']

function ComponentCard({ item, selected, onToggle, onDetails, managed }) {
  return (
    <article className="component-card">
      <button type="button" onClick={() => onDetails(item.uuid)} className="card-visual"
        data-category={item.category} aria-label={`Открыть ${item.name}`}>
        <CategoryIcon category={item.category} size={48} />
      </button>
      <div className="card-content">
        <span className="muted card-category">{categoryInfo(item.category).single}</span>
        <button type="button" onClick={() => onDetails(item.uuid)} className="text-button card-name">{item.name}</button>
        <p className="card-description">{item.description}</p>
        <div className="card-bottom">
          <div>
            <strong className="card-price">{formatPrice(item.price)}</strong>
            <span className={item.quantity_stock > 0 ? 'stock in-stock' : 'stock'}>
              {item.quantity_stock > 0 ? `В наличии · ${item.quantity_stock} шт.` : 'Нет в наличии'}
            </span>
          </div>
          {!managed && <button type="button" className={`button icon-button ${selected ? 'selected' : 'secondary'}`}
            aria-label={selected ? `Убрать ${item.name} из сборки` : `Добавить ${item.name} в сборку`}
            aria-pressed={selected} onClick={() => onToggle(item)}>
            {selected ? <Check size={19} /> : <Plus size={19} />}
          </button>}
        </div>
      </div>
    </article>
  )
}

export default function Catalog({ managed = false, category, setCategory, cart, onToggle, onDetails, onCreate, revision }) {
  const [search, setSearch] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [pageState, setPage] = useState({ category, page: 1 })
  const page = pageState.category === category ? pageState.page : 1
  const [filters, setFilters] = useState(emptyFilters)
  const [showFilters, setShowFilters] = useState(false)
  const activeFields = Object.entries(filters).filter(([key, value]) => key !== 'categories' && value).length
  const hasFilters = Boolean(searchQuery || category || activeFields)

  useEffect(() => {
    const timer = setTimeout(() => setSearchQuery(search.trim()), 260)
    return () => clearTimeout(timer)
  }, [search])

  const load = useCallback((signal) => {
    const categories = category ? category.split(',') : []
    const params = componentFilterParams({ ...filters, categories }, searchQuery)
    return api.listComponents({ ...params, page, per_page: pageSize }, signal)
    // A catalog mutation invalidates the current page.
  }, [page, searchQuery, category, filters, revision])
  const { data, error, retry } = useLoad(load)

  function clearFilters() {
    setCategory('')
    setSearch('')
    setSearchQuery('')
    setFilters(emptyFilters)
    setPage({ category: '', page: 1 })
  }

  return (
    <section id="catalog" className="catalog-section" aria-labelledby="catalog-heading">
      <div className="section-heading">
        <div>
          {managed ? <h1 id="catalog-heading">Управление каталогом</h1> : <h2 id="catalog-heading">Каталог комплектующих</h2>}
          <p>{managed ? 'Добавляйте позиции, обновляйте характеристики и остатки.' : 'Выберите детали для своей сборки.'}</p>
        </div>
        {managed && <button className="button primary" type="button" onClick={onCreate}><Plus size={18} /> Добавить компонент</button>}
      </div>
      <div className="catalog-toolbar">
        <form role="search" className="search-field" onSubmit={(event) => { event.preventDefault(); setSearchQuery(search.trim()) }}>
          <Search size={19} />
          <input type="search" aria-label="Поиск комплектующих" placeholder="Поиск в каталоге"
            value={search} onChange={(event) => { setSearch(event.target.value); setPage({ category, page: 1 }) }} />
        </form>
        <button type="button" className="button secondary" onClick={() => setShowFilters(true)}>
          <SlidersHorizontal size={18} /> Фильтры {activeFields > 0 && <span className="filter-count">{activeFields}</span>}
        </button>
      </div>
      <div className="category-list" aria-label="Быстрый выбор категории">
        <button type="button" className={`chip ${category ? '' : 'active'}`} aria-pressed={!category}
          onClick={() => { setCategory(''); setPage({ category: '', page: 1 }) }}><Grid2X2 size={15} /> Все</button>
        {quickCategories.map((key) => {
          const { icon: Icon, label } = categories[key]
          return <button type="button" key={key} className={`chip ${category === key ? 'active' : ''}`}
            aria-pressed={category === key} onClick={() => { setCategory(key); setPage({ category: key, page: 1 }) }}>
            <Icon size={16} /> {label}
          </button>
        })}
      </div>
      {category && !quickCategories.includes(category) && <p className="active-category">
        <Boxes size={16} /> {category.split(',').map((key) => categoryInfo(key).label).join(', ')}
      </p>}
      {error && <ErrorNotice message={error} retry={retry} />}
      {!data && !error && <Loading text="Загружаем комплектующие…" />}
      {data?.length === 0 && (
        <div className="empty-state">
          <span className="empty-icon"><PackageOpen size={26} /></span>
          <h3>{hasFilters || page > 1 ? 'Комплектующие не найдены' : 'Каталог пока пуст'}</h3>
          <p>{hasFilters ? 'Измените запрос или сбросьте фильтры.' : page > 1 ? 'Вернитесь на предыдущую страницу.' : 'Добавьте комплектующие через управление каталогом.'}</p>
          {hasFilters && <button type="button" className="button secondary" onClick={clearFilters}>Сбросить фильтры</button>}
          {!hasFilters && page === 1 && (managed
            ? <button type="button" className="button secondary" onClick={onCreate}>Добавить компонент</button>
            : <a className="button secondary" href="#manage">Управление каталогом</a>)}
        </div>
      )}
      {!!data?.length && (
        <div className="component-grid">
          {data.map((item) => <ComponentCard key={item.uuid} item={item} managed={managed}
            onDetails={onDetails} onToggle={onToggle} selected={cart.some(({ uuid }) => uuid === item.uuid)} />)}
        </div>
      )}
      {(page > 1 || data?.length === pageSize) && (
        <div className="pagination" aria-label="Страницы каталога">
          <button type="button" className="button secondary small" disabled={page === 1}
            onClick={() => setPage({ category, page: page - 1 })}><ChevronLeft size={17} /> Назад</button>
          <span>Страница {page}</span>
          <button type="button" className="button secondary small" disabled={data?.length !== pageSize}
            onClick={() => setPage({ category, page: page + 1 })}>Далее <ChevronRight size={17} /></button>
        </div>
      )}
      {showFilters && <CatalogFilters current={{ ...filters, categories: category ? category.split(',') : [] }}
        onClose={() => setShowFilters(false)} onApply={(next) => {
          const nextCategory = next.categories.join(',')
          setFilters(next)
          setCategory(nextCategory)
          setPage({ category: nextCategory, page: 1 })
          setShowFilters(false)
        }} />}
    </section>
  )
}
