import { useState } from 'react'
import { categories, escapeSearch, listText } from './data'
import { Dialog, ErrorNotice, Field } from './ui'

export const emptyFilters = {
  names: '', uuids: '', countries: '', tags: '', min_price: '', max_price: '',
  min_qty_stock: '', categories: [],
}

export function CatalogFilters({ current, onApply, onClose }) {
  const [filters, setFilters] = useState(current)
  const [error, setError] = useState('')
  const change = (key, value) => setFilters((state) => ({ ...state, [key]: value }))

  function submit(event) {
    event.preventDefault()
    if (Number(filters.max_price) > 0 && Number(filters.min_price) > Number(filters.max_price)) {
      setError('Минимальная цена превышает максимальную.')
      return
    }
    onApply(filters)
  }

  return (
    <Dialog title="Фильтры каталога" onClose={onClose}>
      <form className="form-stack" onSubmit={submit}>
        <fieldset>
          <legend>Категории</legend>
          <div className="check-grid">
            {Object.entries(categories).map(([key, { label }]) => (
              <label className="checkbox" key={key}>
                <input type="checkbox" checked={filters.categories.includes(key)} onChange={(event) => {
                  change('categories', event.target.checked
                    ? [...filters.categories, key]
                    : filters.categories.filter((value) => value !== key))
                }} />
                {label}
              </label>
            ))}
          </div>
        </fieldset>
        <div className="form-grid">
          <Field label="Цена от, ₽"><input type="number" min="0" max="100000000" step=".01"
            value={filters.min_price} onChange={(event) => change('min_price', event.target.value)} /></Field>
          <Field label="Цена до, ₽"><input type="number" min="0" max="100000000" step=".01"
            value={filters.max_price} onChange={(event) => change('max_price', event.target.value)} /></Field>
          <Field label="Минимальный остаток"><input type="number" min="0" max="1000" step="1"
            value={filters.min_qty_stock} onChange={(event) => change('min_qty_stock', event.target.value)} /></Field>
          <Field label="Страны производителя"><input value={filters.countries} placeholder="Через запятую"
            onChange={(event) => change('countries', event.target.value)} /></Field>
          <Field label="Теги"><input value={filters.tags} placeholder="Через запятую"
            onChange={(event) => change('tags', event.target.value)} /></Field>
          <Field label="Точные названия"><input value={filters.names} placeholder="Через запятую"
            onChange={(event) => change('names', event.target.value)} /></Field>
          <Field label="UUID комплектующих" className="full-width"><input value={filters.uuids} placeholder="Через запятую"
            onChange={(event) => change('uuids', event.target.value)} /></Field>
        </div>
        {error && <ErrorNotice message={error} />}
        <div className="dialog-actions">
          <button className="button secondary" type="button" onClick={() => { setFilters(emptyFilters); setError('') }}>
            Сбросить
          </button>
          <button className="button primary">Применить</button>
        </div>
      </form>
    </Dialog>
  )
}

export function componentFilterParams(filters, search) {
  return {
    search: escapeSearch(search),
    categories: filters.categories,
    names: listText(filters.names),
    uuids: listText(filters.uuids),
    countries: listText(filters.countries),
    tags: listText(filters.tags),
    min_price: filters.min_price,
    max_price: filters.max_price,
    min_qty_stock: filters.min_qty_stock,
  }
}
