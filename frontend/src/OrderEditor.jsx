import { useEffect, useMemo, useState } from 'react'
import { Check, Minus, Plus, Search, SlidersHorizontal, X } from 'lucide-react'
import { api } from './api'
import { CatalogFilters, componentFilterParams, emptyFilters } from './CatalogFilters'
import { categories, categoryInfo, formatPrice, isUUID, listText } from './data'
import { CategoryIcon, Dialog, ErrorNotice, Field, ItemRow, Loading } from './ui'

const pageSize = 10

function filterSelected(items, filters) {
  const search = new RegExp(filters.search, 'iu')
  return items.filter((item) =>
    (!filters.categories.length || filters.categories.includes(item.category)) &&
    (!filters.names.length || filters.names.includes(item.name)) &&
    (!filters.uuids.length || filters.uuids.includes(item.uuid)) &&
    (!filters.countries.length || filters.countries.includes(item.manufacturer?.country)) &&
    (!filters.tags.length || filters.tags.some((tag) => item.tags?.includes(tag))) &&
    item.price >= Number(filters.min_price) &&
    (!Number(filters.max_price) || item.price <= Number(filters.max_price)) &&
    item.quantity_stock >= Number(filters.min_qty_stock) &&
    [item.name, item.description, ...(item.tags ?? [])].some((text) => search.test(text ?? '')),
  )
}

function ComponentOptions({ items, originalIds, selectedIds, onToggle }) {
  return (
    <ul className="order-options">
      {items.map((item) => {
        const selected = selectedIds.has(item.uuid)
        const original = originalIds.has(item.uuid)
        const status = selected ? (original ? 'В заказе' : 'Будет добавлено')
          : (original ? 'Будет убрано' : 'Не выбрано')
        return (
          <li key={item.uuid} className="order-option" data-selected={selected}>
            <CategoryIcon category={item.category} size={18} />
            <div className="order-option-info">
              <strong>{item.name}</strong>
              <div className="order-option-meta">
                <span>{categoryInfo(item.category).single}</span>
                <span className={`order-option-status ${original !== selected ? 'is-changed' : ''}`}>
                  {selected && <Check size={13} />}{status}
                </span>
              </div>
            </div>
            <span className="order-option-price">{formatPrice(item.price)}</span>
            <button type="button" className={`button small ${selected ? 'selected' : 'secondary'}`}
              aria-label={`${selected ? 'Убрать' : 'Добавить'} ${item.name}`} onClick={() => onToggle(item)}>
              {selected ? <Minus size={15} /> : <Plus size={15} />}
              {selected ? 'Убрать' : 'Добавить'}
            </button>
          </li>
        )
      })}
    </ul>
  )
}

function CatalogOptions({ filters, onlyUnselected, ...options }) {
  const [request, setRequest] = useState({ page: 1 })
  const [result, setResult] = useState({ items: [], page: 0, hasMore: true, error: '' })
  const items = onlyUnselected ? result.items.filter(({ uuid }) => !options.selectedIds.has(uuid)) : result.items
  const loading = !result.error && request.page !== result.page
  const skippedPage = !items.length && result.hasMore && !result.error

  useEffect(() => {
    const controller = new AbortController()
    api.listComponents({ ...filters, page: request.page, per_page: pageSize }, controller.signal)
      .then(
        (batch) => {
          if (controller.signal.aborted) return
          setResult((previous) => {
            const seen = new Set(previous.items.map(({ uuid }) => uuid))
            return {
              items: [...previous.items, ...batch.filter(({ uuid }) => !seen.has(uuid))],
              page: request.page,
              hasMore: batch.length === pageSize,
              error: '',
            }
          })
        },
        (error) => {
          if (!controller.signal.aborted) setResult((previous) => ({ ...previous, error: error.message }))
        },
      )
    return () => controller.abort()
  }, [filters, request])

  useEffect(() => {
    // Catalog pages can contain only items that are already selected.
    if (skippedPage && !loading) setRequest({ page: result.page + 1 })
  }, [skippedPage, loading, result.page])

  return (
    <>
      {!!items.length && <ComponentOptions items={items} {...options} />}
      {result.error && <ErrorNotice message={result.error} retry={() => {
        setResult((previous) => ({ ...previous, error: '' }))
        setRequest({ page: request.page })
      }} />}
      {(loading || skippedPage) && <Loading text="Загружаем комплектующие…" />}
      {!items.length && !result.hasMore && !result.error && (
        <div className="order-editor-empty">
          <p>{onlyUnselected ? 'Невыбранных комплектующих не найдено.' : 'Комплектующие не найдены.'}</p>
        </div>
      )}
      {!!items.length && result.hasMore && !loading && !result.error && (
        <button type="button" className="button secondary order-load-more"
          onClick={() => setRequest({ page: result.page + 1 })}>Показать ещё</button>
      )}
    </>
  )
}

export default function OrderEditor({ order, onClose, onSaved }) {
  const [selected, setSelected] = useState(order.components)
  const [extraRemoved, setExtraRemoved] = useState('')
  const [search, setSearch] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [filters, setFilters] = useState(emptyFilters)
  const [showFilters, setShowFilters] = useState(false)
  const [scope, setScope] = useState('all')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const originalIds = useMemo(() => new Set(order.components.map(({ uuid }) => uuid)), [order.components])
  const selectedIds = useMemo(() => new Set(selected.map(({ uuid }) => uuid)), [selected])
  const params = useMemo(() => componentFilterParams(filters, searchQuery), [filters, searchQuery])
  const activeFilters = Object.entries(filters).filter(([key, value]) => key !== 'categories' && Boolean(value)).length
  const hasFilters = Boolean(activeFilters || filters.categories.length || search)
  const additions = [...selectedIds].filter((id) => !originalIds.has(id))
  const manualRemovals = listText(extraRemoved.toLowerCase())
  const removals = [...new Set([...originalIds].filter((id) => !selectedIds.has(id)).concat(manualRemovals))]
  const hasChanges = additions.length > 0 || removals.length > 0

  useEffect(() => {
    const timer = setTimeout(() => setSearchQuery(search.trim()), 260)
    return () => clearTimeout(timer)
  }, [search])

  function resetFilters() {
    setSearch('')
    setSearchQuery('')
    setFilters(emptyFilters)
  }

  function toggle(item) {
    setError('')
    setSelected((items) => items.some(({ uuid }) => uuid === item.uuid)
      ? items.filter(({ uuid }) => uuid !== item.uuid)
      : [...items, item])
  }

  async function submit(event) {
    event.preventDefault()
    if (busy || !hasChanges) return
    if (manualRemovals.some((uuid) => !isUUID(uuid))) {
      setError('Проверьте UUID позиций, указанных для удаления.')
      return
    }
    if (manualRemovals.some((uuid) => selectedIds.has(uuid))) {
      setError('Уберите из выбранных позиций комплектующие, указанные для удаления по UUID.')
      return
    }
    if (!selected.length) {
      setError('Оставьте в заказе хотя бы одно комплектующее.')
      return
    }
    setBusy(true)
    setError('')
    try {
      await api.updateOrder(order.uuid, { add_component_uuids: additions, delete_component_uuids: removals })
      onSaved('Состав заказа обновлён.')
    } catch (error) {
      setError(error.message)
    } finally {
      setBusy(false)
    }
  }

  const optionProps = { originalIds, selectedIds, onToggle: toggle }
  const filteredSelection = scope === 'selected' ? filterSelected(selected, params) : []
  return (
    <>
      <Dialog title="Изменить состав заказа" onClose={onClose} busy={busy} className="order-editor">
        <form onSubmit={submit}>
          <fieldset className="order-editor-content" disabled={busy}>
            <div className="order-picker">
              <div className="order-scope" role="group" aria-label="Отбор по выбору">
                {[['all', 'Все'], ['selected', `Выбрано (${selected.length})`], ['unselected', 'Не выбрано']].map(([id, label]) => (
                  <button key={id} type="button" className="chip" aria-pressed={scope === id}
                    onClick={() => setScope(id)}>{label}</button>
                ))}
              </div>
              <div className="catalog-toolbar order-catalog-toolbar">
                <div className="search-field">
                  <Search size={18} />
                  <input type="search" aria-label="Поиск комплектующих для заказа" placeholder="Поиск деталей"
                    value={search} onChange={(event) => setSearch(event.target.value)}
                    onKeyDown={(event) => {
                      if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
                        event.preventDefault()
                        setSearchQuery(search.trim())
                      }
                    }} />
                </div>
                <button type="button" className="button secondary" onClick={() => setShowFilters(true)}>
                  <SlidersHorizontal size={17} /> Фильтры {activeFilters > 0 && <span className="filter-count">{activeFilters}</span>}
                </button>
              </div>
              <div className="order-catalog-category">
                <Field label="Категория">
                  <select value={filters.categories.length > 1 ? 'multiple' : (filters.categories[0] ?? '')}
                    onChange={(event) => {
                      const category = event.target.value
                      setFilters((current) => ({ ...current, categories: category ? [category] : [] }))
                    }}>
                    <option value="">Все категории</option>
                    {filters.categories.length > 1 && <option value="multiple" disabled>Несколько категорий</option>}
                    {Object.entries(categories).map(([key, { label }]) => <option key={key} value={key}>{label}</option>)}
                  </select>
                </Field>
                {hasFilters && <button type="button" className="text-button accent-text" onClick={resetFilters}>Сбросить фильтры</button>}
              </div>
              {scope === 'selected'
                ? filteredSelection.length
                  ? <ComponentOptions items={filteredSelection} {...optionProps} />
                  : <div className="order-editor-empty">
                    <p>{selected.length ? 'Выбранных позиций с такими фильтрами нет.' : 'Выберите комплектующие из каталога.'}</p>
                  </div>
                : <CatalogOptions key={JSON.stringify(params)} filters={params} onlyUnselected={scope === 'unselected'}
                  {...optionProps} />}
            </div>
            <aside className="order-selection panel" aria-label="Состав после сохранения">
              <h3>Выбрано · {selected.length}</h3>
              {selected.length ? selected.map((item) => (
                <ItemRow key={item.uuid} item={item}>
                  <button type="button" className="button icon-button quiet"
                    aria-label={`Убрать ${item.name} из выбранных`} onClick={() => toggle(item)}><X size={15} /></button>
                </ItemRow>
              )) : <p className="muted">Комплектующие пока не выбраны.</p>}
            </aside>
            <details className="order-manual-removal">
              <summary>Удалить позицию, которой больше нет в каталоге</summary>
              <div className="details-content">
                <Field label="UUID удаляемых позиций"><input value={extraRemoved} placeholder="Через запятую"
                  onChange={(event) => { setExtraRemoved(event.target.value); setError('') }} /></Field>
              </div>
            </details>
          </fieldset>
          <div className="order-editor-footer">
            {error && <ErrorNotice message={error} />}
            <div className="order-editor-actions">
              <p className="muted" aria-live="polite">
                {hasChanges ? `Добавить: ${additions.length} · Убрать: ${removals.length}` : 'Состав без изменений'}
              </p>
              <div className="dialog-actions">
                <button className="button secondary" type="button" disabled={busy} onClick={onClose}>Отмена</button>
                <button className="button primary" disabled={busy || !hasChanges}>
                  {busy ? 'Сохраняем…' : 'Сохранить состав'}
                </button>
              </div>
            </div>
          </div>
        </form>
      </Dialog>
      {showFilters && <CatalogFilters current={filters} onClose={() => setShowFilters(false)} onApply={(next) => {
        setFilters(next)
        setShowFilters(false)
      }} />}
    </>
  )
}
