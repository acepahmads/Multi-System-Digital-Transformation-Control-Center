<template>
  <div
    class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:shadow-card-hover hover:border-slate-300 transition-all duration-200 flex flex-col justify-between cursor-pointer group"
    @click="$emit('select', system)"
  >
    <!-- Card Header -->
    <div>
      <div class="flex items-start justify-between mb-2">
        <div class="flex items-center space-x-2.5">
          <div
            class="w-9 h-9 rounded-xl flex items-center justify-center text-white shrink-0 shadow-xs"
            :style="{ backgroundColor: system.color || '#2563eb' }"
          >
            <AppIcon :name="system.icon || 'layers'" size="18" />
          </div>
          <div>
            <span class="text-[10px] font-bold font-mono uppercase tracking-wider text-slate-400">
              {{ system.code }}
            </span>
            <h3 class="text-sm font-bold text-slate-900 group-hover:text-blue-600 transition-colors leading-snug line-clamp-1">
              {{ system.name }}
            </h3>
          </div>
        </div>
        <HealthBadge :status="system.status" />
      </div>

      <!-- Category & Description -->
      <div class="mb-4">
        <span class="inline-block text-[11px] font-medium text-slate-500 bg-slate-100/80 px-2 py-0.5 rounded mb-2">
          {{ system.category }}
        </span>
        <p class="text-xs text-slate-500 line-clamp-2 leading-relaxed">
          {{ system.description }}
        </p>
      </div>
    </div>

    <!-- Progress Bar Section -->
    <div class="pt-2 border-t border-slate-100">
      <div class="flex justify-between items-center text-xs mb-1.5">
        <span class="text-slate-500 font-medium">Progress</span>
        <span class="font-bold text-slate-900">{{ Math.round(system.progress) }}%</span>
      </div>
      <ProgressBar :progress="system.progress" :showLabel="false" size="md" />

      <!-- Metrics Row (Modules, Tasks, Completed) as in Section 6 -->
      <div class="grid grid-cols-3 gap-2 mt-4 pt-3 border-t border-slate-50 text-center text-xs">
        <div class="bg-slate-50/80 rounded-lg py-1.5">
          <span class="text-[10px] text-slate-400 block font-medium">Modules</span>
          <span class="font-bold text-slate-800">{{ system.modules_count || 0 }}</span>
        </div>
        <div class="bg-slate-50/80 rounded-lg py-1.5">
          <span class="text-[10px] text-slate-400 block font-medium">Tasks</span>
          <span class="font-bold text-slate-800">{{ system.tasks_count || 0 }}</span>
        </div>
        <div class="bg-slate-50/80 rounded-lg py-1.5">
          <span class="text-[10px] text-slate-400 block font-medium">Completed</span>
          <span class="font-bold text-emerald-600">{{ system.completed_tasks || 0 }}</span>
        </div>
      </div>

      <!-- Current Milestone & Owner Footer -->
      <div class="mt-3 pt-2.5 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-400">
        <span class="truncate max-w-[150px]" :title="system.current_milestone">
          ● {{ system.current_milestone || 'In Development' }}
        </span>
        <span class="font-medium text-slate-500 truncate max-w-[110px]">
          Due: {{ system.target_completion }}
        </span>
      </div>

      <!-- Action Buttons (Edit, Delete, Inspect) -->
      <div class="mt-2.5 pt-2 border-t border-slate-100 flex items-center justify-between">
        <span class="text-[11px] font-semibold text-blue-600 group-hover:text-blue-700 flex items-center">
          Inspect Details &rarr;
        </span>
        <div class="flex items-center space-x-1">
          <button
            type="button"
            class="p-1.5 rounded-lg text-slate-400 hover:text-blue-600 hover:bg-blue-50 transition-colors"
            title="Edit System"
            @click.stop="$emit('edit', system)"
          >
            <AppIcon name="edit" size="14" />
          </button>
          <button
            type="button"
            class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors"
            title="Delete System"
            @click.stop="$emit('delete', system)"
          >
            <AppIcon name="trash" size="14" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import AppIcon from '../common/AppIcon.vue';
import HealthBadge from '../common/HealthBadge.vue';
import ProgressBar from '../common/ProgressBar.vue';

export default {
  name: 'SystemCard',
  components: { AppIcon, HealthBadge, ProgressBar },
  props: {
    system: {
      type: Object,
      required: true,
    },
  },
};
</script>
