<template>
  <div class="bg-white border border-slate-200/80 rounded-xl p-5 shadow-card hover:shadow-card-hover transition-all duration-200">
    <div class="flex items-center justify-between mb-3">
      <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">{{ title }}</span>
      <div :class="['w-9 h-9 rounded-lg flex items-center justify-center', iconBgClass]">
        <AppIcon :name="icon" :className="iconColorClass" size="18" />
      </div>
    </div>
    <div class="flex items-baseline space-x-2">
      <span class="text-2xl font-bold tracking-tight text-slate-900">{{ value }}</span>
      <span v-if="suffix" class="text-sm font-medium text-slate-500">{{ suffix }}</span>
    </div>
    <div v-if="subtext" class="mt-2 flex items-center text-xs text-slate-500">
      <span :class="subtextClass">{{ subtext }}</span>
    </div>
  </div>
</template>

<script>
import AppIcon from './AppIcon.vue';

export default {
  name: 'KpiCard',
  components: { AppIcon },
  props: {
    title: { type: String, required: true },
    value: { type: [String, Number], required: true },
    suffix: { type: String, default: '' },
    icon: { type: String, default: 'dashboard' },
    iconBgClass: { type: String, default: 'bg-blue-50' },
    iconColorClass: { type: String, default: 'text-blue-600' },
    subtext: { type: String, default: '' },
    subtextClass: { type: String, default: 'text-slate-500' },
  },
};
</script>
