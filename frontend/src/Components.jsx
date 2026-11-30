import { useCallback, useState } from 'react'
import { Check, Pencil, Plus, Trash2 } from 'lucide-react'
import { api } from './api'
import { categories, categoryInfo, formatPrice, listText } from './data'
import { CategoryIcon, Dialog, ErrorNotice, Field, Loading, useLoad } from './ui'

const measurements = { length: 'Длина, см', width: 'Ширина, см', height: 'Высота, см', weight: 'Вес, кг' }
const metadataTypes = { string: 'Текст', int: 'Целое число', float: 'Дробное число', bool: 'Да / нет' }

function metadataRows(metadata = {}) {
  return Object.entries(metadata).map(([name, values], id) => {
    const [type, value] = Object.entries(values)[0] ?? ['string', '']
    return { id, name, type, value: String(value) }
  })
}

function readMetadata(rows) {
  const entries = rows.map(({ name, type, value }) => {
    const key = name.trim()
    if (!key) throw new Error('Укажите имя каждой характеристики.')
    let parsed = value
    if (type === 'bool') parsed = value === 'true'
    if (type === 'float') parsed = Number(value)
    if (type === 'int') {
      if (!/^-?\d+$/.test(value) || value.length > 20) throw new Error(`«${key}» должно быть целым числом.`)
      parsed = BigInt(value)
      if (BigInt.asIntN(64, parsed) !== parsed) throw new Error(`«${key}» выходит за диапазон 64-битного целого числа.`)
    }
    return [key, { [type]: parsed }]
  })
  const result = Object.fromEntries(entries)
  if (Object.keys(result).length !== rows.length) throw new Error('Имена характеристик должны быть уникальными.')
  return result
}

function normalizedMetadata(metadata = {}) {
  return Object.fromEntries(Object.entries(metadata).sort(([first], [second]) => first.localeCompare(second, 'ru'))
    .map(([key, value]) => [key, 'int' in value ? { int: String(value.int) } : value]))
}

function ComponentEditor({ item, onClose, onSaved }) {
  const [dimensions, setDimensions] = useState(Boolean(Object.keys(item?.dimensions ?? {}).length))
  const [metadata, setMetadata] = useState(() => metadataRows(item?.metadata))
  const [nextKey, setNextKey] = useState(metadata.length)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  function changeRow(id, fields) {
    setMetadata((rows) => rows.map((row) => row.id === id ? { ...row, ...fields } : row))
  }

  async function submit(event) {
    event.preventDefault()
    if (busy) return
    setError('')
    const fields = new FormData(event.currentTarget)
    try {
      const tagText = String(fields.get('tags'))
      const previousTags = item?.tags ?? []
      const body = {
        name: String(fields.get('name')).trim(),
        description: String(fields.get('description')).trim(),
        category: fields.get('category'),
        price: Number(fields.get('price')),
        quantity_stock: Number(fields.get('quantity_stock')),
        manufacturer: {
          name: String(fields.get('manufacturer')).trim(),
          country: String(fields.get('country')).trim(),
          website: String(fields.get('website')).trim(),
        },
        tags: tagText === previousTags.join(', ') ? previousTags : listText(tagText),
        metadata: readMetadata(metadata),
      }
      if ([body.name, body.description, body.manufacturer.name].some((value) => Array.from(value).length < 3)) {
        throw new Error('Название, описание и имя производителя должны содержать не менее трёх символов.')
      }
      if (dimensions) {
        body.dimensions = Object.fromEntries(Object.keys(measurements).map((key) => [key, Number(fields.get(key))]))
        for (const [key, value] of Object.entries(body.dimensions)) {
          const limit = key === 'weight' ? 40 : 300
          if (!(value > 0 && value < limit)) {
            throw new Error(`«${measurements[key]}» должно быть больше 0 и меньше ${limit}.`)
          }
        }
      }
      let patch = body
      if (item) {
        const previous = {
          ...item,
          manufacturer: { name: item.manufacturer?.name ?? '', country: item.manufacturer?.country ?? '', website: item.manufacturer?.website ?? '' },
          dimensions: Object.fromEntries(Object.keys(measurements).map((key) => [key, item.dimensions?.[key]])),
          tags: item.tags ?? [],
          metadata: item.metadata ?? {},
        }
        patch = Object.fromEntries(Object.entries(body).filter(([key, value]) => (
          key === 'metadata'
            ? JSON.stringify(normalizedMetadata(value)) !== JSON.stringify(normalizedMetadata(previous.metadata))
            : JSON.stringify(value) !== JSON.stringify(previous[key])
        )))
        if (!Object.keys(patch).length) throw new Error('Измените хотя бы одно поле.')
      }
      setBusy(true)
      if (item) {
        await api.updateComponent(item.uuid, patch)
        onSaved({ ...item, ...patch }, 'Комплектующее обновлено.')
      } else {
        const { uuid } = await api.createComponent(body)
        onSaved({ uuid }, 'Комплектующее добавлено.')
      }
    } catch (error) {
      setError(error.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog title={item ? 'Редактирование компонента' : 'Новое комплектующее'} onClose={onClose} busy={busy} wide>
      <form className="form-stack" onSubmit={submit}>
        <fieldset disabled={busy} className="form-stack">
          <div className="form-grid">
            <Field label="Название" className="full-width"><input name="name" required minLength={3} maxLength={254} defaultValue={item?.name} /></Field>
            <Field label="Категория" className="full-width">
              <select name="category" required defaultValue={item?.category ?? ''}>
                <option value="" disabled>Выберите категорию</option>
                {Object.entries(categories).map(([key, { label }]) => <option key={key} value={key}>{label}</option>)}
              </select>
            </Field>
            <Field label="Цена, ₽"><input name="price" type="number" min=".01" max="100000000" step=".01" required defaultValue={item?.price} /></Field>
            <Field label="Остаток, шт."><input name="quantity_stock" type="number" min="0" max="1000" step="1" required defaultValue={item?.quantity_stock ?? 0} /></Field>
            <Field label="Описание" className="full-width"><textarea name="description" rows={3} required minLength={3} maxLength={2048} defaultValue={item?.description} /></Field>
            <Field label="Производитель"><input name="manufacturer" required minLength={3} maxLength={254} defaultValue={item?.manufacturer?.name} /></Field>
            <Field label="Страна производителя"><input name="country" maxLength={100} defaultValue={item?.manufacturer?.country} /></Field>
            <Field label="Сайт производителя"><input name="website" maxLength={254} placeholder="https://…" defaultValue={item?.manufacturer?.website} /></Field>
            <Field label="Теги через запятую"><input name="tags" defaultValue={item?.tags?.join(', ')} /></Field>
          </div>
          <div className="form-divider" />
          <label className="checkbox">
            <input type="checkbox" checked={dimensions} disabled={Boolean(Object.keys(item?.dimensions ?? {}).length)}
              onChange={(event) => setDimensions(event.target.checked)} />
            Указать габариты и вес
          </label>
          {dimensions && <div className="form-grid">
            {Object.entries(measurements).map(([key, label]) => (
              <Field key={key} label={label}><input name={key} type="number" step="any" required min="0"
                max={key === 'weight' ? 40 : 300} defaultValue={item?.dimensions?.[key]} /></Field>
            ))}
          </div>}
          <div className="form-divider" />
          <div className="inline-heading">
            <h3>Характеристики</h3>
            <button className="button small secondary" type="button" onClick={() => {
              setMetadata([...metadata, { id: nextKey, name: '', type: 'string', value: '' }])
              setNextKey(nextKey + 1)
            }}><Plus size={16} /> Добавить</button>
          </div>
          {metadata.map(({ id, name, type, value }) => (
            <div className="metadata-row" key={id}>
              <Field label="Название"><input required value={name} onChange={(event) => changeRow(id, { name: event.target.value })} /></Field>
              <Field label="Тип"><select value={type} onChange={(event) => {
                const next = event.target.value
                changeRow(id, { type: next, value: next === 'bool' ? 'true' : '' })
              }}>
                {Object.entries(metadataTypes).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
              </select></Field>
              <Field label="Значение">
                {type === 'bool'
                  ? <select value={value} onChange={(event) => changeRow(id, { value: event.target.value })}>
                    <option value="true">Да</option><option value="false">Нет</option>
                  </select>
                  : <input type={type === 'float' ? 'number' : 'text'} inputMode={type === 'int' ? 'numeric' : undefined}
                    step={type === 'float' ? 'any' : undefined} required={type !== 'string'} value={value}
                    onChange={(event) => changeRow(id, { value: event.target.value })} />}
              </Field>
              <button className="button icon-button quiet danger-text" type="button" aria-label="Удалить характеристику"
                onClick={() => setMetadata(metadata.filter((row) => row.id !== id))}><Trash2 size={18} /></button>
            </div>
          ))}
        </fieldset>
        {error && <ErrorNotice message={error} />}
        <div className="dialog-actions">
          <button type="button" className="button secondary" onClick={onClose} disabled={busy}>Отмена</button>
          <button className="button primary" disabled={busy}>{busy ? 'Сохраняем…' : 'Сохранить'}</button>
        </div>
      </form>
    </Dialog>
  )
}

function safeWebsite(value) {
  try {
    const url = new URL(value)
    if (url.protocol === 'http:' || url.protocol === 'https:') return url.href
  } catch {
    // Plain manufacturer names or hostnames can still be displayed as text.
  }
  return null
}

function ComponentDetails({ id, managed, selected, onToggle, onClose, onSaved, onDeleted }) {
  const load = useCallback((signal) => api.component(id, signal), [id])
  const { data: item, error, retry } = useLoad(load)
  const [view, setView] = useState('details')
  const [busy, setBusy] = useState(false)
  const [deleteError, setDeleteError] = useState('')

  async function remove() {
    setBusy(true)
    setDeleteError('')
    try {
      await api.deleteComponent(id)
      onDeleted(id)
    } catch (error) {
      setDeleteError(error.message)
    } finally {
      setBusy(false)
    }
  }

  if (view === 'edit') return <ComponentEditor item={item} onClose={() => setView('details')} onSaved={onSaved} />
  if (view === 'delete') {
    return (
      <Dialog title="Удалить комплектующее?" onClose={() => setView('details')} busy={busy}>
        <p>Позиция «{item.name}» будет удалена из каталога.</p>
        {deleteError && <ErrorNotice message={deleteError} />}
        <div className="dialog-actions">
          <button className="button secondary" type="button" disabled={busy} onClick={() => setView('details')}>Отмена</button>
          <button className="button danger" type="button" disabled={busy} onClick={remove}>{busy ? 'Удаляем…' : 'Удалить'}</button>
        </div>
      </Dialog>
    )
  }

  const specification = item ? [
    ...Object.entries(item.dimensions ?? {}).map(([key, value]) => [measurements[key] ?? key, value]),
    ...metadataRows(item.metadata).map(({ name, type, value }) => [name, type === 'bool' ? (value === 'true' ? 'Да' : 'Нет') : value]),
  ] : []
  const website = safeWebsite(item?.manufacturer?.website)

  return (
    <Dialog title={item?.name ?? 'Комплектующее'} onClose={onClose}>
      {error && <ErrorNotice message={error} retry={retry} />}
      {!item && !error && <Loading />}
      {item && (
        <div className="form-stack">
          <div className="detail-summary">
            <CategoryIcon category={item.category} size={27} />
            <div><span className="muted">{categoryInfo(item.category).single}</span><strong>{formatPrice(item.price)}</strong></div>
            <span className={`stock ${item.quantity_stock > 0 ? 'in-stock' : ''}`}>
              {item.quantity_stock > 0 ? `В наличии · ${item.quantity_stock} шт.` : 'Нет в наличии'}
            </span>
          </div>
          <p className="detail-description">{item.description}</p>
          <dl className="detail-list">
            <div><dt>Производитель</dt><dd>{item.manufacturer?.name || '—'}</dd></div>
            {item.manufacturer?.country && <div><dt>Страна</dt><dd>{item.manufacturer.country}</dd></div>}
            {item.manufacturer?.website && <div><dt>Сайт</dt><dd>{website
              ? <a href={website} target="_blank" rel="noreferrer">{item.manufacturer.website}</a>
              : item.manufacturer.website}</dd></div>}
            {specification.map(([label, value], index) => <div key={index}><dt>{label}</dt><dd>{value}</dd></div>)}
            <div><dt>UUID</dt><dd className="identifier">{item.uuid}</dd></div>
          </dl>
          {!!item.tags?.length && <div className="tag-list">{item.tags.map((tag, index) => <span className="tag" key={index}>{tag}</span>)}</div>}
          <div className="dialog-actions">
            {managed
              ? <>
                <button className="button secondary danger-text" type="button" onClick={() => setView('delete')}><Trash2 size={17} /> Удалить</button>
                <button className="button primary" type="button" onClick={() => setView('edit')}><Pencil size={17} /> Редактировать</button>
              </>
              : <button className={`button ${selected ? 'secondary' : 'primary'}`} type="button" onClick={() => onToggle(item)}>
                {selected ? <Check size={17} /> : <Plus size={17} />}{selected ? 'Убрать из сборки' : 'Добавить в сборку'}
              </button>}
          </div>
        </div>
      )}
    </Dialog>
  )
}

export function ComponentModal({ modal, ...props }) {
  if (modal.type === 'create') return <ComponentEditor onClose={props.onClose} onSaved={props.onSaved} />
  return <ComponentDetails id={modal.id} managed={modal.managed} {...props} />
}
