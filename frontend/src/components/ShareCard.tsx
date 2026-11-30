import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { QRCodeSVG } from 'qrcode.react'

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    // Fallback for non-secure contexts where the Clipboard API is unavailable.
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    ta.remove()
  }
}

export default function ShareCard({ url }: { url: string }) {
  const [copied, setCopied] = useState(false)
  async function copy() {
    await copyText(url)
    setCopied(true)
    window.setTimeout(() => setCopied(false), 1600)
  }
  return (
    <div className="share-card">
      <div className="share-qr"><QRCodeSVG value={url} size={132} level="M" marginSize={1} /></div>
      <div className="share-info">
        <b>Share this poll</b>
        <p className="muted small">Scan the code or send the link. Anyone with it can vote and watch live.</p>
        <div className="share-link"><input readOnly value={url} onFocus={e => e.currentTarget.select()} aria-label="Poll link" /></div>
        <button className="button button-dark button-small" onClick={copy}>
          {copied ? <><Check size={14} /> Copied</> : <><Copy size={14} /> Copy link</>}
        </button>
      </div>
    </div>
  )
}
