<template>
  <div class="w-full">
    <div v-if="showLabel" class="flex justify-between items-center mb-1.5 text-xs">
      <span class="font-medium text-slate-600">{{ label }}</span>
      <span class="font-semibold text-slate-900">{{ formattedProgress }}%</span>
    </div>
    <div :class="['w-full bg-slate-100 rounded-full overflow-hidden', sizeClass]">
      <div
        :class="['h-full rounded-full transition-all duration-500 ease-out', colorClass]"
        :style="{ width: `${clampedProgress}%` }"
      ></div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'ProgressBar',
  props: {
    progress: {
      type: [Number, String],
      default: 0,
    },
    label: {
      type: String,
      default: 'Progress',
    },
    showLabel: {
      type: Boolean,
      default: true,
    },
    size: {
      type: String,
      default: 'md', // sm, md, lg
    },
    color: {
      type: String,
      default: '', // blue, emerald, amber, rose, or auto based on %
    },
  },
  computed: {
    clampedProgress() {
      const p = parseFloat(this.progress) || 0;
      return Math.min(100, Math.max(0, p));
    },
    formattedProgress() {
      return Math.round(this.clampedProgress);
    },
    sizeClass() {
      if (this.size === 'sm') return 'h-1.5';
      if (this.size === 'lg') return 'h-3';
      return 'h-2';
    },
    colorClass() {
      if (this.color === 'emerald' || this.color === 'green') return 'bg-emerald-500';
      if (this.color === 'amber' || this.color === 'orange') return 'bg-amber-500';
      if (this.color === 'rose' || this.color === 'red') return 'bg-rose-500';
      if (this.color === 'blue') return 'bg-blue-600';

      // Auto color
      if (this.clampedProgress === 100) return 'bg-emerald-500';
      if (this.clampedProgress < 40) return 'bg-amber-500';
      return 'bg-blue-600';
    },
  },
};
</script>
