<script setup>
import { ReloadOutlined } from '@ant-design/icons-vue'
import { getStatisticsApi } from '~@/api/student/deduction'

const message = useMessage()
const loading = ref(false)
const dateRange = ref([])
const statistics = reactive({
  totalStudents: 0,
  totalRecords: 0,
  totalPoints: 0,
  topStudents: [],
  trend: [],
  classStats: [],
})

async function init() {
  loading.value = true
  try {
    const res = await getStatisticsApi({
      startDate: dateRange.value?.[0],
      endDate: dateRange.value?.[1],
    })
    if (res.code === 0)
      Object.assign(statistics, res.data)
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function onReset() {
  dateRange.value = []
  init()
}

onMounted(init)
</script>

<template>
  <page-container>
    <a-card mb-4>
      <a-space wrap>
        <span>统计日期：</span>
        <a-range-picker v-model:value="dateRange" value-format="YYYY-MM-DD" />
        <a-button type="primary" :loading="loading" @click="init">统计</a-button>
        <a-button :loading="loading" @click="onReset">重置</a-button>
        <a-button type="text" :loading="loading" @click="init">
          <template #icon><ReloadOutlined /></template>
        </a-button>
      </a-space>
    </a-card>

    <a-row :gutter="[16, 16]" mb-4>
      <a-col :xs="24" :sm="8">
        <a-card>
          <a-statistic title="学生总数" :value="statistics.totalStudents" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="8">
        <a-card>
          <a-statistic title="扣分记录数" :value="statistics.totalRecords" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="8">
        <a-card>
          <a-statistic title="累计扣分" :value="statistics.totalPoints" :value-style="{ color: '#cf1322' }" />
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :lg="12">
        <a-card title="扣分最多的学生" :loading="loading">
          <a-table
            :row-key="record => record.studentNo || record.name"
            size="small"
            :data-source="statistics.topStudents"
            :pagination="false"
          >
            <a-table-column title="排名" :width="70">
              <template #default="{ index }">{{ index + 1 }}</template>
            </a-table-column>
            <a-table-column title="学生" data-index="name" />
            <a-table-column title="班级" data-index="className" />
            <a-table-column title="学号" data-index="studentNo" />
            <a-table-column title="扣分" data-index="points" :width="80">
              <template #default="{ text }">
                <a-tag color="red">{{ text }}</a-tag>
              </template>
            </a-table-column>
          </a-table>
        </a-card>
      </a-col>
      <a-col :xs="24" :lg="12">
        <a-card title="班级扣分统计" :loading="loading">
          <a-table
            row-key="classId"
            size="small"
            :data-source="statistics.classStats"
            :pagination="false"
          >
            <a-table-column title="班级" data-index="className" />
            <a-table-column title="学生数" data-index="studentCount" :width="90" />
            <a-table-column title="记录数" data-index="recordCount" :width="90" />
            <a-table-column title="扣分" data-index="points" :width="80">
              <template #default="{ text }">
                <a-tag color="orange">{{ text }}</a-tag>
              </template>
            </a-table-column>
          </a-table>
        </a-card>
      </a-col>
      <a-col :span="24">
        <a-card title="扣分趋势（最近 30 天）" :loading="loading">
          <a-table
            row-key="date"
            size="small"
            :data-source="statistics.trend"
            :pagination="false"
          >
            <a-table-column title="日期" data-index="date" />
            <a-table-column title="记录数" data-index="count" />
            <a-table-column title="扣分数" data-index="points" />
          </a-table>
        </a-card>
      </a-col>
    </a-row>
  </page-container>
</template>
