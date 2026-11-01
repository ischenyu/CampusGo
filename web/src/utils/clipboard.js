/**
 * 复制文本到剪贴板。
 * 优先使用 navigator.clipboard（需安全上下文），否则回退到 textarea + execCommand，
 * 以兼容手机浏览器和 http 内网环境。
 * @returns {Promise<boolean>} 是否复制成功
 */
export async function copyText(text) {
  const value = `${text ?? ''}`
  if (!value)
    return false
  try {
    if (navigator.clipboard?.writeText && window.isSecureContext) {
      await navigator.clipboard.writeText(value)
      return true
    }
  }
  catch (e) {
    console.warn('clipboard api failed, fallback to execCommand', e)
  }
  return legacyCopy(value)
}

function legacyCopy(text) {
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.setAttribute('readonly', '')
  textarea.style.position = 'fixed'
  textarea.style.top = '-1000px'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.select()
  textarea.setSelectionRange(0, textarea.value.length)
  let ok = false
  try {
    ok = document.execCommand('copy')
  }
  catch (e) {
    console.error(e)
  }
  finally {
    document.body.removeChild(textarea)
  }
  return ok
}
