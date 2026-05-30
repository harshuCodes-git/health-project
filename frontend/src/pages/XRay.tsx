import { useState, useRef, useCallback, useEffect } from 'react'
import { xray } from '../lib/api'
import type { XRayJob, BoundingBox } from '../types'
import { useNavigate } from 'react-router-dom'

export function XRay() {
  const [file, setFile] = useState<File | null>(null)
  const [preview, setPreview] = useState<string | null>(null)
  const [job, setJob] = useState<XRayJob | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const imageRef = useRef<HTMLImageElement>(null)
  const navigate = useNavigate()

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    const f = e.dataTransfer.files[0]
    if (f && (f.type === 'image/png' || f.type === 'image/jpeg')) {
      setFile(f)
      setPreview(URL.createObjectURL(f))
      setError('')
    } else {
      setError('Only PNG and JPEG files are accepted')
    }
  }, [])

  const handleFileInput = (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0]
    if (f) {
      setFile(f)
      setPreview(URL.createObjectURL(f))
      setError('')
    }
  }

  const handleUpload = async () => {
    if (!file) return
    setLoading(true)
    setError('')
    try {
      const res = await xray.upload(file)
      const jobId = res.data.job_id
      pollStatus(jobId)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Upload failed')
      setLoading(false)
    }
  }

  const pollStatus = async (jobId: string) => {
    const interval = setInterval(async () => {
      try {
        const res = await xray.status(jobId)
        const j: XRayJob = res.data
        setJob(j)

        if (j.status === 'done' || j.status === 'failed') {
          clearInterval(interval)
          setLoading(false)
        }
      } catch {
        clearInterval(interval)
        setLoading(false)
        setError('Failed to check job status')
      }
    }, 2000)
  }

  useEffect(() => {
    if (job?.status === 'done' && job.bounding_boxes && canvasRef.current && imageRef.current) {
      const canvas = canvasRef.current
      const ctx = canvas.getContext('2d')
      const img = imageRef.current
      if (!ctx) return

      canvas.width = img.naturalWidth
      canvas.height = img.naturalHeight
      ctx.drawImage(img, 0, 0)

      ctx.strokeStyle = '#00ff00'
      ctx.lineWidth = 3
      ctx.font = '14px sans-serif'
      ctx.fillStyle = '#00ff00'

      job.bounding_boxes.forEach((box: BoundingBox) => {
        const x = box.x * canvas.width
        const y = box.y * canvas.height
        const w = box.width * canvas.width
        const h = box.height * canvas.height
        ctx.strokeRect(x, y, w, h)
        ctx.fillText(`${box.label} (${(box.confidence * 100).toFixed(0)}%)`, x, y - 5)
      })
    }
  }, [job])

  return (
    <div className="xray-page">
      <nav className="navbar">
        <h1>X-Ray Analysis</h1>
        <button onClick={() => navigate('/dashboard')}>Dashboard</button>
      </nav>

      <div className="xray-content">
        <div
          className="drop-zone"
          onDragOver={(e) => e.preventDefault()}
          onDrop={handleDrop}
        >
          {preview ? (
            <img src={preview} alt="Preview" ref={imageRef} />
          ) : (
            <p>Drag & drop an X-ray image here, or click to select</p>
          )}
          <input type="file" accept=".png,.jpg,.jpeg" onChange={handleFileInput} hidden id="file-input" />
          <label htmlFor="file-input" className="file-label">Choose File</label>
        </div>

        {error && <div className="error-msg">{error}</div>}

        {file && !loading && !job && (
          <button onClick={handleUpload} className="upload-btn">
            Upload & Analyze
          </button>
        )}

        {loading && (
          <div className="status">
            <div className="spinner" />
            <p>Analyzing... ({job?.status || 'queued'})</p>
          </div>
        )}

        {job?.status === 'done' && (
          <div className="results">
            <h3>Analysis Results</h3>
            <canvas ref={canvasRef} className="overlay-canvas" />

            <div className="findings">
              <h4>Findings</h4>
              {job.findings && (
                <ul>
                  {Object.entries(job.findings).map(([k, v]) => (
                    <li key={k}>
                      <strong>{k}:</strong> {String(v)}
                    </li>
                  ))}
                </ul>
              )}
              <p>Confidence: {((job.confidence || 0) * 100).toFixed(1)}%</p>
            </div>
          </div>
        )}

        {job?.status === 'failed' && (
          <div className="error-msg">Analysis failed: {job.error_msg}</div>
        )}
      </div>
    </div>
  )
}
