<script setup>
import { Line } from '@antv/g2plot'

const props = defineProps({
  data: {
    type: Array,
    default: () => [],
  },
})

const container = ref()
let chart

function renderChart() {
  if (!container.value)
    return
  chart?.destroy()
  chart = undefined
  if (!props.data.length)
    return
  chart = new Line(container.value, {
    data: props.data,
    xField: 'date',
    yField: 'value',
    seriesField: 'type',
    smooth: true,
    height: 300,
    autoFit: true,
    legend: { position: 'top' },
    xAxis: { tickCount: 6 },
    yAxis: { title: false },
    tooltip: { shared: true },
    color: ['#1677ff', '#ff4d4f'],
    point: { size: 3, shape: 'circle' },
  })
  chart.render()
}

onMounted(renderChart)
watch(() => props.data, renderChart, { deep: true })
onBeforeUnmount(() => {
  chart?.destroy()
  chart = undefined
})
</script>

<template>
  <div ref="container" style="height: 300px" />
</template>
