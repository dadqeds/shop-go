import { useState } from 'react'

const demoPhotos = {
  'Демо-футболка': 'tee',
  'Демо-худи': 'hoodie',
  'Демо-кепка': 'cap',
}

export default function ProductPhoto({ name, src }) {
  const [failedSrc, setFailedSrc] = useState(null)
  const tile = demoPhotos[name]

  if (src && src !== failedSrc) {
    return <div className="shop-photo"><img src={src} alt={name} onError={() => setFailedSrc(src)} /></div>
  }
  if (tile) {
    return <div className="shop-photo" role="img" aria-label={name}><div className={`shop-photo__tile shop-photo__tile--${tile}`} /></div>
  }
  return <div className="shop-photo shop-photo--empty" aria-hidden="true">Фото пока нет</div>
}
