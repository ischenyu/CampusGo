import { basicRouteMap } from './router-modules.js'
import { AccessEnum } from '~@/utils/constant'

export default [
  {
    path: '/dashboard',
    redirect: '/dashboard/analysis',
    name: 'Dashboard',
    meta: {
      title: '仪表盘',
      icon: 'DashboardOutlined',
    },
    component: basicRouteMap.RouteView,
    children: [
      {
        path: '/dashboard/analysis',
        name: 'DashboardAnalysis',
        component: () => import('~/pages/dashboard/analysis/index.vue'),
        meta: {
          title: '数据总览',
        },
      },
    ],
  },
  {
    path: '/access',
    redirect: '/access/common',
    name: 'Access',
    meta: {
      title: '权限模块',
      icon: 'ClusterOutlined',
    },
    component: basicRouteMap.RouteView,
    children: [
      {
        path: '/access/common',
        name: 'AccessCommon',
        component: () => import('~/pages/access/common.vue'),
        meta: {
          title: '通用权限',
        },
      },
      {
        path: '/access/admin',
        name: 'AccessAdmin',
        component: () => import('~/pages/access/admin.vue'),
        meta: {
          title: '管理员',
          access: [AccessEnum.ADMIN],
        },
      },
      {
        path: '/access/role',
        name: 'AccessRoles',
        component: () => import('~/pages/access/role.vue'),
        meta: {
          title: '角色管理',
        },
      },
      {
        path: '/access/menu',
        name: 'AccessMenu',
        component: () => import('~/pages/access/menu.vue'),
        meta: {
          title: '菜单管理',
        },
      },
      {
        path: '/access/api',
        name: 'AccessAPI',
        component: () => import('~/pages/access/api.vue'),
        meta: {
          title: 'API 管理',
        },
      },
    ],
  },
  {
    path: '/student',
    redirect: '/student/students',
    name: 'Student',
    meta: {
      title: '学生管理',
      icon: 'TeamOutlined',
    },
    component: basicRouteMap.RouteView,
    children: [
      {
        path: '/student/students',
        name: 'StudentList',
        component: () => import('~/pages/student/student.vue'),
        meta: {
          title: '学生列表',
        },
      },
      {
        path: '/student/deductions',
        name: 'StudentDeductions',
        component: () => import('~/pages/student/deduction.vue'),
        meta: {
          title: '扣分记录',
        },
      },
      {
        path: '/student/class',
        name: 'StudentClass',
        component: () => import('~/pages/student/class.vue'),
        meta: {
          title: '班级管理',
        },
      },
      {
        path: '/student/statistics',
        name: 'StudentStatistics',
        component: () => import('~/pages/student/statistics.vue'),
        meta: {
          title: '统计报表',
        },
      },
      {
        path: '/student/attendance',
        name: 'StudentAttendance',
        component: () => import('~/pages/student/attendance.vue'),
        meta: {
          title: '查课模式',
          keepAlive: true,
        },
      },
      {
        path: '/student/attendance-records',
        name: 'StudentAttendanceRecords',
        component: () => import('~/pages/student/attendance-records.vue'),
        meta: {
          title: '查课记录',
        },
      },
      {
        path: '/student/weekly-reports',
        name: 'StudentWeeklyReports',
        component: () => import('~/pages/student/weekly-reports.vue'),
        meta: {
          title: '学生周报',
        },
      },
      {
        path: '/student/divisions',
        name: 'StudentDivisions',
        component: () => import('~/pages/student/divisions.vue'),
        meta: {
          title: '学部管理',
        },
      },
    ],
  },
  {
    path: '/tools',
    redirect: '/tools/system',
    name: 'Tools',
    meta: {
      title: '系统工具',
      icon: 'ToolOutlined',
    },
    component: basicRouteMap.RouteView,
    children: [
      {
        path: '/tools/system',
        name: 'ToolsSystem',
        component: () => import('~/pages/tools/system.vue'),
        meta: {
          title: '系统信息',
        },
      },
      {
        path: '/tools/message',
        name: 'ToolsMessage',
        component: () => import('~/pages/tools/message.vue'),
        meta: {
          title: '消息管理',
        },
      },
      {
        path: '/tools/pincode',
        name: 'ToolsPinCode',
        component: () => import('~/pages/tools/pincode.vue'),
        meta: {
          title: '卡密管理',
        },
      },
    ],
  },
  {
    path: '/account',
    redirect: '/account/center',
    name: 'Account',
    meta: {
      title: '个人页',
      icon: 'UserOutlined',
    },
    component: basicRouteMap.RouteView,
    children: [
      {
        path: '/account/center',
        name: 'AccountCenter',
        component: () => import('~/pages/account/center.vue'),
        meta: {
          title: '个人主页',
        },
      },
      {
        path: '/account/settings',
        name: 'AccountSettings',
        component: () => import('~/pages/account/settings.vue'),
        meta: {
          title: '个人设置',
        },
      },
      {
        path: '/account/settings/:id',
        name: 'AccountSettings1',
        component: () => import('~/pages/account/settings.vue'),
        meta: {
          title: '个人设置1',
          hideInMenu: true,
          parentKeys: ['/account/settings'],
        },
      },
      {
        path: '/account/api-keys',
        name: 'AccountApiKeys',
        component: () => import('~/pages/account/api-keys.vue'),
        meta: {
          title: 'API 密钥',
        },
      },
    ],
  },
]
