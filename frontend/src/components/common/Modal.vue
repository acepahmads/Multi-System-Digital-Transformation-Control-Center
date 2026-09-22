<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
    <!-- Backdrop -->
    <div
      class="fixed inset-0 bg-slate-900/40 backdrop-blur-sm transition-opacity"
      @click="close"
    ></div>

    <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
      <div
        :class="['relative transform overflow-hidden rounded-2xl bg-white text-left shadow-2xl transition-all sm:my-8 w-full border border-slate-200/80', maxWidthClass]"
      >
        <!-- Modal Header -->
        <div class="flex items-center justify-between border-b border-slate-100 px-6 py-4">
          <div>
            <h3 class="text-lg font-semibold leading-6 text-slate-900" id="modal-title">
              {{ title }}
            </h3>
            <p v-if="subtitle" class="text-xs text-slate-500 mt-0.5">{{ subtitle }}</p>
          </div>
          <button
            type="button"
            class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 transition-colors"
            @click="close"
          >
            <AppIcon name="x" size="18" />
          </button>
        </div>

        <!-- Modal Body -->
        <div class="px-6 py-5 max-h-[calc(100vh-200px)] overflow-y-auto">
          <slot></slot>
        </div>

        <!-- Modal Footer -->
        <div v-if="$slots.footer" class="border-t border-slate-100 bg-slate-50/50 px-6 py-3.5 flex justify-end space-x-3">
          <slot name="footer"></slot>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import AppIcon from './AppIcon.vue';

export default {
  name: 'Modal',
  components: { AppIcon },
  props: {
    isOpen: { type: Boolean, default: false },
    title: { type: String, default: '' },
    subtitle: { type: String, default: '' },
    maxWidth: { type: String, default: 'lg' }, // sm, md, lg, xl, 2xl, 3xl
  },
  computed: {
    maxWidthClass() {
      const map = {
        sm: 'sm:max-w-sm',
        md: 'sm:max-w-md',
        lg: 'sm:max-w-lg',
        xl: 'sm:max-w-xl',
        '2xl': 'sm:max-w-2xl',
        '3xl': 'sm:max-w-3xl',
        '4xl': 'sm:max-w-4xl',
      };
      return map[this.maxWidth] || 'sm:max-w-lg';
    },
  },
  methods: {
    close() {
      this.$emit('close');
    },
  },
};
</script>
