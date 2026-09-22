<template>
  <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border', config.container]">
    <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', config.dot]"></span>
    {{ statusText }}
  </span>
</template>

<script>
export default {
  name: 'HealthBadge',
  props: {
    status: {
      type: String,
      default: 'ON TRACK',
    },
  },
  computed: {
    statusText() {
      return this.status.toUpperCase();
    },
    config() {
      const s = this.status.toUpperCase();
      if (s === 'ON TRACK') {
        return {
          container: 'bg-emerald-50 text-emerald-700 border-emerald-200/80',
          dot: 'bg-emerald-500 animate-pulse',
        };
      }
      if (s === 'AT RISK') {
        return {
          container: 'bg-amber-50 text-amber-700 border-amber-200/80',
          dot: 'bg-amber-500',
        };
      }
      if (s === 'BLOCKED') {
        return {
          container: 'bg-rose-50 text-rose-700 border-rose-200/80',
          dot: 'bg-rose-500',
        };
      }
      if (s === 'COMPLETED' || s === 'DONE') {
        return {
          container: 'bg-blue-50 text-blue-700 border-blue-200/80',
          dot: 'bg-blue-500',
        };
      }
      return {
        container: 'bg-slate-50 text-slate-700 border-slate-200/80',
        dot: 'bg-slate-400',
      };
    },
  },
};
</script>
