import { useEffect, useRef, useState } from 'react'
import { CircleAlert, X } from 'lucide-react'
import { categoryInfo, formatPrice } from './data'

export function useStoredState(key, initialValue) {
  const [value, setValue] = useState(() => {
    try {
      const stored = localStorage.getItem(`buildlab.${key}`)
      if (stored !== null) return JSON.parse(stored)
    } catch {
      // Storage can be unavailable in a restricted browser session.
    }
    return typeof initialValue === 'function' ? initialValue() : initialValue
  })

  useEffect(() => {
    try {
      localStorage.setItem(`buildlab.${key}`, JSON.stringify(value))
    } catch {
      // The current session can still use in-memory state.
    }
  }, [key, value])

  return [value, setValue]
}

export function useLoad(load) {
  const [state, setState] = useState({ data: null, error: '' })
  const [revision, refresh] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    setState({ data: null, error: '' })
    load(controller.signal).then(
      (data) => {
        if (!controller.signal.aborted) setState({ data, error: '' })
      },
      (error) => {
        if (!controller.signal.aborted) setState({ data: null, error: error.message })
      },
    )
    return () => controller.abort()
  }, [load, revision])

  return { ...state, retry: () => refresh((value) => value + 1) }
}

export function Dialog({ title, onClose, children, busy = false, wide = false, className = '' }) {
  const dialog = useRef(null)
  useEffect(() => {
    const node = dialog.current
    node.showModal()
    return () => node.close()
  }, [])

  return (
    <dialog ref={dialog} className={`dialog ${wide ? 'dialog-wide' : ''} ${className}`} aria-label={title}
      onCancel={(event) => { event.preventDefault(); if (!busy) onClose() }}>
      <div className="dialog-head">
        <h2>{title}</h2>
        <button type="button" className="button icon-button quiet" aria-label="Закрыть"
          disabled={busy} onClick={onClose}><X size={21} /></button>
      </div>
      <div className="dialog-body">{children}</div>
    </dialog>
  )
}

export function Field({ label, children, className = '' }) {
  return <label className={`field ${className}`}><span>{label}</span>{children}</label>
}

export function ErrorNotice({ message, retry }) {
  return (
    <div className="error-notice" role="alert">
      <CircleAlert size={20} />
      <p>{message}</p>
      {retry && <button type="button" className="button secondary small" onClick={retry}>Повторить</button>}
    </div>
  )
}

export function Loading({ text = 'Загрузка…' }) {
  return <div className="loading muted" role="status"><span className="spinner" />{text}</div>
}

export function CategoryIcon({ category, size = 21 }) {
  const Icon = categoryInfo(category).icon
  return <span className="category-icon" aria-hidden="true"><Icon size={size} strokeWidth={1.7} /></span>
}

export function ItemRow({ item, children, onDetails }) {
  return (
    <div className="item-row">
      <CategoryIcon category={item.category} size={18} />
      <div className="item-row-text">
        {onDetails
          ? <button className="text-button item-name" type="button" onClick={() => onDetails(item.uuid)}>{item.name}</button>
          : <strong className="item-name">{item.name}</strong>}
        <span className="muted">{categoryInfo(item.category).single}</span>
      </div>
      <span className="item-price">{formatPrice(item.price)}</span>
      {children}
    </div>
  )
}
