<template>
  <div
    class="bg-white border border-slate-200/90 rounded-xl p-3.5 shadow-xs hover:shadow-card hover:border-slate-300 transition-all duration-150 cursor-pointer text-left select-none group"
    @click="$emit('open', task)"
  >
    <!-- System & Module breadcrumb -->
    <div class="flex items-center justify-between text-[11px] text-slate-400 mb-1.5">
      <span class="truncate font-medium text-blue-600 max-w-[140px]">
        {{ task.system_name || 'System' }} <span v-if="task.module_name">/ {{ task.module_name }}</span>
      </span>
      <span :class="['font-semibold text-[10px] px-2 py-0.5 rounded-full', priorityClass]">
        ● {{ task.priority }}
      </span>
    </div>

    <!-- Task Title -->
    <h4 class="text-xs font-bold text-slate-800 group-hover:text-blue-600 transition-colors line-clamp-2 mb-2 leading-snug">
      {{ task.title }}
    </h4>

    <!-- Progress Bar -->
    <div class="mb-3">
      <div class="flex justify-between items-center text-[10px] text-slate-400 mb-1">
        <span>Progress</span>
        <span class="font-semibold text-slate-700">{{ Math.round(task.progress) }}%</span>
      </div>
      <div class="w-full bg-slate-100 rounded-full h-1.5 overflow-hidden">
        <div
          :class="['h-full rounded-full transition-all duration-300', task.progress === 100 ? 'bg-emerald-500' : 'bg-blue-600']"
          :style="{ width: `${task.progress}%` }"
        ></div>
      </div>
    </div>

    <!-- Footer: Owner, Subtasks count, Due Date -->
    <div class="pt-2 border-t border-slate-50 flex items-center justify-between text-[11px] text-slate-500">
      <div class="flex items-center space-x-1 truncate max-w-[110px]" :title="task.owner">
        <span class="w-5 h-5 rounded-full bg-slate-100 text-slate-600 font-semibold flex items-center justify-center text-[9px] shrink-0 border border-slate-200">
          {{ task.owner ? task.owner[0] : 'U' }}
        </span>
        <span class="truncate text-[10px]">{{ task.owner || 'Unassigned' }}</span>
      </div>

      <div class="flex items-center space-x-2 text-[10px] text-slate-400">
        <span v-if="subtasksCount > 0" class="flex items-center" title="Checklist Subtasks">
          ✓ {{ completedSubtasksCount }}/{{ subtasksCount }}
        </span>
        <span v-if="task.due_date" class="font-medium text-slate-500">
          Due: {{ formatDueDate(task.due_date) }}
        </span>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'TaskCard',
  props: {
    task: {
      type: Object,
      required: true,
    },
  },
  computed: {
    priorityClass() {
      const p = this.task.priority || 'Medium';
      if (p === 'Urgent' || p === 'Critical') return 'bg-rose-50 text-rose-600 border border-rose-200';
      if (p === 'High') return 'bg-amber-50 text-amber-700 border border-amber-200';
      if (p === 'Medium') return 'bg-blue-50 text-blue-700 border border-blue-200';
      return 'bg-slate-100 text-slate-600 border border-slate-200';
    },
    subtasksCount() {
      return this.task.subtasks ? this.task.subtasks.length : 0;
    },
    completedSubtasksCount() {
      if (!this.task.subtasks) return 0;
      return this.task.subtasks.filter((s) => s.is_completed).length;
    },
  },
  methods: {
    formatDueDate(dateStr) {
      if (!dateStr) return '';
      // Format YYYY-MM-DD to "Sep 24"
      const parts = dateStr.split('-');
      if (parts.length === 3) {
        const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
        const monthIndex = parseInt(parts[1], 10) - 1;
        return `${months[monthIndex]} ${parseInt(parts[2], 10)}`;
      }
      return dateStr;
    },
  },
};
</script>
