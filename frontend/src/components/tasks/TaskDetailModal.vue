<template>
  <Modal
    :isOpen="isOpen"
    title="Edit Task Details"
    :subtitle="task ? `${task.system_name || 'System'} • ${task.module_name || 'Module'}` : ''"
    maxWidth="3xl"
    @close="$emit('close')"
  >
    <div v-if="task" class="grid grid-cols-1 md:grid-cols-3 gap-6 text-xs">
      <!-- Left 2 Cols: Main Info, Checklist & Comments -->
      <div class="md:col-span-2 space-y-5">
        <!-- Task Title Edit -->
        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Task Title *</label>
          <input
            v-model="task.title"
            type="text"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-sm font-bold text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <!-- Description Edit -->
        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Description</label>
          <textarea
            v-model="task.description"
            rows="3"
            class="w-full bg-slate-50 border border-slate-200 rounded-xl p-3 text-slate-700 leading-relaxed focus:outline-none focus:border-blue-500"
            placeholder="Detailed description, requirements, or steps..."
          ></textarea>
        </div>

        <!-- Subtasks Checklist (Section 10 Progress Tracking with CRUD) -->
        <div>
          <div class="flex items-center justify-between mb-2">
            <h5 class="text-xs font-bold uppercase tracking-wider text-slate-500">
              Checklist & Subtasks ({{ completedSubtasksCount }}/{{ subtasks.length }})
            </h5>
            <span class="text-xs font-semibold text-blue-600">{{ Math.round(task.progress) }}% Done</span>
          </div>

          <!-- Progress Bar -->
          <div class="w-full bg-slate-100 rounded-full h-1.5 overflow-hidden mb-3">
            <div
              :class="['h-full rounded-full transition-all duration-300', task.progress === 100 ? 'bg-emerald-500' : 'bg-blue-600']"
              :style="{ width: `${task.progress}%` }"
            ></div>
          </div>

          <!-- Checklist items list with delete action -->
          <div class="space-y-1.5 bg-slate-50/70 p-2.5 rounded-xl border border-slate-100">
            <div
              v-for="sub in subtasks"
              :key="sub.id"
              class="flex items-center justify-between p-1.5 rounded-lg hover:bg-white transition-colors group"
            >
              <div class="flex items-start space-x-2.5 flex-1 mr-2">
                <input
                  type="checkbox"
                  :checked="sub.is_completed"
                  @change="toggleSubtask(sub)"
                  class="mt-0.5 rounded text-blue-600 focus:ring-blue-500 cursor-pointer"
                />
                <span
                  :class="[
                    'text-xs cursor-pointer select-none leading-normal',
                    sub.is_completed ? 'line-through text-slate-400' : 'text-slate-800'
                  ]"
                  @click="toggleSubtask(sub)"
                >
                  {{ sub.title }}
                </span>
              </div>
              <button
                type="button"
                @click="deleteSubtask(sub)"
                class="p-1 rounded text-slate-300 hover:text-rose-600 hover:bg-rose-50 transition-colors"
                title="Remove checklist item"
              >
                <AppIcon name="trash" size="13" />
              </button>
            </div>

            <!-- Add new subtask input -->
            <div class="flex items-center space-x-2 pt-2 mt-1 border-t border-slate-100">
              <input
                v-model="newSubtaskTitle"
                type="text"
                placeholder="Add new subtask item..."
                class="flex-1 bg-white border border-slate-200 rounded-lg px-2.5 py-1 text-xs focus:outline-none focus:border-blue-500"
                @keydown.enter.prevent="addSubtask"
              />
              <button
                type="button"
                @click="addSubtask"
                class="px-2.5 py-1 rounded-lg bg-slate-200 hover:bg-blue-600 hover:text-white text-slate-700 text-xs font-semibold transition-colors"
              >
                Add Item
              </button>
            </div>
          </div>
        </div>

        <!-- Technical Metadata (Git branch, PR, Release, Env) -->
        <div class="pt-3 border-t border-slate-100">
          <h5 class="text-xs font-bold uppercase tracking-wider text-slate-400 mb-2">Technical Details</h5>
          <div class="grid grid-cols-2 gap-2 text-xs">
            <div>
              <label class="text-[10px] font-medium text-slate-400 block mb-0.5">Git Branch</label>
              <input
                v-model="task.git_branch"
                type="text"
                placeholder="feat/..."
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 font-mono text-[11px] text-slate-800 focus:outline-none focus:border-blue-500"
              />
            </div>
            <div>
              <label class="text-[10px] font-medium text-slate-400 block mb-0.5">Pull Request URL</label>
              <input
                v-model="task.pull_request"
                type="text"
                placeholder="https://github.com/..."
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-[11px] text-blue-600 focus:outline-none focus:border-blue-500"
              />
            </div>
            <div>
              <label class="text-[10px] font-medium text-slate-400 block mb-0.5">Environment</label>
              <input
                v-model="task.environment"
                type="text"
                placeholder="Development, Staging, Production"
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-[11px] text-slate-800 focus:outline-none focus:border-blue-500"
              />
            </div>
            <div>
              <label class="text-[10px] font-medium text-slate-400 block mb-0.5">Target Release</label>
              <input
                v-model="task.release_tag"
                type="text"
                placeholder="v1.0.0"
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-[11px] text-slate-800 focus:outline-none focus:border-blue-500"
              />
            </div>
          </div>
        </div>

        <!-- Discussion & Comments -->
        <div class="pt-3 border-t border-slate-100">
          <h5 class="text-xs font-bold uppercase tracking-wider text-slate-400 mb-2">Discussion</h5>
          <div class="space-y-2 mb-3">
            <div
              v-for="c in comments"
              :key="c.id"
              class="text-xs bg-slate-50 p-2.5 rounded-xl border border-slate-100"
            >
              <div class="flex items-center justify-between text-[10px] text-slate-400 mb-1">
                <span class="font-semibold text-slate-700">{{ c.author }}</span>
                <span>Just now</span>
              </div>
              <p class="text-slate-700">{{ c.content }}</p>
            </div>
          </div>

          <!-- Add Comment Form -->
          <div class="flex space-x-2">
            <input
              v-model="newComment"
              type="text"
              placeholder="Add comment..."
              class="flex-1 bg-slate-50 border border-slate-200 rounded-lg px-3 py-1.5 text-xs focus:outline-none focus:border-blue-500"
              @keydown.enter="submitComment"
            />
            <button
              type="button"
              @click="submitComment"
              class="px-3 py-1.5 rounded-lg bg-blue-600 text-white text-xs font-semibold hover:bg-blue-700 transition-colors shadow-xs"
            >
              Post
            </button>
          </div>
        </div>
      </div>

      <!-- Right 1 Col: Management Sidebar -->
      <div class="space-y-4 bg-slate-50/70 p-4 rounded-xl border border-slate-100 self-start text-xs">
        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Status</label>
          <select
            v-model="task.status"
            class="w-full bg-white border border-slate-200 rounded-lg px-2.5 py-1.5 font-semibold text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option value="BACKLOG">BACKLOG</option>
            <option value="TODO">TODO</option>
            <option value="IN PROGRESS">IN PROGRESS</option>
            <option value="REVIEW">REVIEW</option>
            <option value="TESTING">TESTING</option>
            <option value="DONE">DONE</option>
          </select>
        </div>

        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Priority</label>
          <select
            v-model="task.priority"
            class="w-full bg-white border border-slate-200 rounded-lg px-2.5 py-1.5 font-semibold text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option value="Urgent">Urgent</option>
            <option value="High">High</option>
            <option value="Medium">Medium</option>
            <option value="Low">Low</option>
          </select>
        </div>

        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Assignee / Owner</label>
          <input
            v-model="task.owner"
            type="text"
            class="w-full bg-white border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Team</label>
          <input
            v-model="task.team"
            type="text"
            class="w-full bg-white border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Due Date</label>
          <input
            v-model="task.due_date"
            type="date"
            class="w-full bg-white border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div>
          <label class="text-[10px] font-bold uppercase tracking-wider text-slate-400 block mb-1">Progress (%)</label>
          <input
            v-model.number="task.progress"
            type="number"
            min="0"
            max="100"
            class="w-full bg-white border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>
    </div>

    <!-- Modal Footer with Delete & Save Buttons -->
    <template #footer>
      <div class="flex items-center justify-between w-full">
        <button
          type="button"
          class="inline-flex items-center px-3 py-2 rounded-xl text-xs font-semibold text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
          @click="confirmDeleteTask"
        >
          <AppIcon name="trash" size="14" className="mr-1.5" />
          Delete Task
        </button>

        <div class="flex space-x-2">
          <button
            type="button"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
            @click="$emit('close')"
          >
            Cancel
          </button>
          <button
            type="button"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs cursor-pointer"
            @click="saveTaskChanges"
          >
            Save Changes
          </button>
        </div>
      </div>
    </template>
  </Modal>
</template>

<script>
import AppIcon from '../common/AppIcon.vue';
import Modal from '../common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'TaskDetailModal',
  components: { AppIcon, Modal },
  props: {
    isOpen: { type: Boolean, default: false },
    task: { type: Object, default: null },
  },
  data() {
    return {
      subtasks: [],
      comments: [],
      newComment: '',
      newSubtaskTitle: '',
    };
  },
  computed: {
    completedSubtasksCount() {
      return this.subtasks.filter((s) => s.is_completed).length;
    },
  },
  watch: {
    task: {
      immediate: true,
      handler(val) {
        if (val) {
          this.subtasks = val.subtasks ? [...val.subtasks] : [];
          this.comments = val.comments ? [...val.comments] : [];
        }
      },
    },
  },
  methods: {
    async toggleSubtask(sub) {
      try {
        const res = await api.put(`/subtasks/${sub.id}/toggle`);
        sub.is_completed = !sub.is_completed;
        if (res.data && res.data.task_progress !== undefined) {
          this.task.progress = res.data.task_progress;
          if (res.data.task_progress === 100) {
            this.task.status = 'DONE';
          }
        }
        this.$emit('task-updated', this.task);
      } catch (e) {
        console.error('Failed to toggle subtask', e);
      }
    },
    async addSubtask() {
      if (!this.newSubtaskTitle.trim() || !this.task) return;
      try {
        const res = await api.post(`/tasks/${this.task.id}/subtasks`, {
          title: this.newSubtaskTitle.trim(),
        });
        if (res.data && res.data.subtask) {
          this.subtasks.push(res.data.subtask);
          if (res.data.task_progress !== undefined) {
            this.task.progress = res.data.task_progress;
          }
        }
        this.newSubtaskTitle = '';
        this.$emit('task-updated', this.task);
      } catch (e) {
        console.error('Failed to add subtask', e);
      }
    },
    async deleteSubtask(sub) {
      try {
        const res = await api.delete(`/subtasks/${sub.id}`);
        this.subtasks = this.subtasks.filter((s) => s.id !== sub.id);
        if (res.data && res.data.task_progress !== undefined) {
          this.task.progress = res.data.task_progress;
        }
        this.$emit('task-updated', this.task);
      } catch (e) {
        console.error('Failed to delete subtask', e);
      }
    },
    async saveTaskChanges() {
      try {
        if (this.task.status === 'DONE') {
          this.task.progress = 100;
        }
        await api.put(`/tasks/${this.task.id}`, this.task);
        this.$emit('task-updated', this.task);
        this.$emit('close');
      } catch (e) {
        console.error('Failed to update task', e);
        alert('Failed to save task: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
    async confirmDeleteTask() {
      if (!confirm(`Are you sure you want to delete task: "${this.task.title}"?`)) return;
      try {
        await api.delete(`/tasks/${this.task.id}`);
        this.$emit('task-deleted', this.task);
        this.$emit('close');
      } catch (e) {
        console.error('Failed to delete task', e);
        try {
          await api.post(`/tasks/${this.task.id}/delete`);
          this.$emit('task-deleted', this.task);
          this.$emit('close');
          return;
        } catch (err) {
          // ignore
        }
        alert('Failed to delete task: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
    async submitComment() {
      if (!this.newComment.trim()) return;
      try {
        const res = await api.post(`/tasks/${this.task.id}/comments`, {
          author: localStorage.getItem('activeRole') || 'Engineer',
          content: this.newComment,
        });
        this.comments.push(res.data);
        this.newComment = '';
      } catch (e) {
        console.error('Failed to add comment', e);
      }
    },
  },
};
</script>
