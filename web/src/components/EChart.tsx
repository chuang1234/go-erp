import { useEffect, useRef } from 'react'
import * as echarts from 'echarts'

interface EChartProps {
  option: echarts.EChartsOption
  height?: number | string
  style?: React.CSSProperties
  className?: string
}

// EChart 通用 ECharts 封装：负责初始化、随窗口/容器尺寸自适应、组件卸载时销毁。
export default function EChart({ option, height = 320, style, className }: EChartProps) {
  const elRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<echarts.ECharts | null>(null)

  useEffect(() => {
    if (!elRef.current) return
    const chart = echarts.init(elRef.current)
    chartRef.current = chart

    const onResize = () => chart.resize()
    window.addEventListener('resize', onResize)

    // 侧栏折叠/展开会导致容器宽度变化，用 ResizeObserver 兜底自适应
    const ro = new ResizeObserver(() => chart.resize())
    ro.observe(elRef.current)

    return () => {
      window.removeEventListener('resize', onResize)
      ro.disconnect()
      chart.dispose()
      chartRef.current = null
    }
  }, [])

  useEffect(() => {
    chartRef.current?.setOption(option, true)
  }, [option])

  return <div ref={elRef} className={className} style={{ width: '100%', height, ...style }} />
}
