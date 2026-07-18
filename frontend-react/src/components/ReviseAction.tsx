import { useState } from 'react'
import { Button, Input, Modal } from 'antd'

interface ReviseActionProps {
  onRevise: (reason: string) => void | Promise<void>
}

export function ReviseAction({ onRevise }: ReviseActionProps) {
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleOk() {
    setLoading(true)
    try {
      await onRevise(reason)
      setOpen(false)
      setReason('')
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <Button onClick={() => setOpen(true)}>退回修正</Button>
      <Modal
        title="退回修正"
        open={open}
        onCancel={() => setOpen(false)}
        onOk={handleOk}
        confirmLoading={loading}
        okText="确认退回"
      >
        <Input.TextArea rows={3} placeholder="修正原因（可选）" value={reason} onChange={(e) => setReason(e.target.value)} />
      </Modal>
    </>
  )
}
