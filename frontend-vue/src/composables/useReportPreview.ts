import { ref } from 'vue'
import { useMessage } from 'naive-ui'

export function useReportPreview() {
  const message = useMessage()
  const showPreview = ref(false)
  const previewHtml = ref('')
  const previewTitle = ref('报告预览')
  const previewFilename = ref('report.html')

  async function openReportPreview(
    fetchHtml: () => Promise<string>,
    options?: { title?: string; filename?: string; errorMessage?: string },
  ) {
    try {
      previewHtml.value = await fetchHtml()
      previewTitle.value = options?.title ?? '报告预览'
      previewFilename.value = options?.filename ?? 'report.html'
      showPreview.value = true
    } catch (e) {
      message.error(e instanceof Error ? e.message : options?.errorMessage ?? '预览失败')
    }
  }

  return {
    showPreview,
    previewHtml,
    previewTitle,
    previewFilename,
    openReportPreview,
  }
}
