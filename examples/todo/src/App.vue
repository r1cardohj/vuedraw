<template>
  <View class="container">
    <Text class="title">VueDraw Todo</Text>
    <Text class="summary">{{ remaining }} tasks remaining</Text>
    <View class="editor">
      <Input
        v-model="draft"
        class="task-input"
        placeholder="What needs to be done?"
        :accessibility="{ label: 'New task' }"
        @enter="addTodo"
      />
      <Button class="add" @click="addTodo">Add</Button>
    </View>
    <VirtualList class="list" :items="todos" :item-height="68" :item-key="todoKey">
      <template #default="{ item: todo }">
        <View class="todo-row">
          <CheckBox
            v-model:checked="todo.done"
            :accessibility="{ label: `Mark ${todo.text} as completed` }"
          />
          <Text :class="todo.done ? 'todo-text done' : 'todo-text'">{{ todo.text }}</Text>
          <Button
            class="delete"
            :accessibility="{ label: `Delete ${todo.text}` }"
            @click="removeTodo(todo.id)"
          >
            Delete
          </Button>
        </View>
      </template>
      <template #empty>
        <Text class="empty">No tasks yet</Text>
      </template>
    </VirtualList>
  </View>
</template>

<script setup lang="ts">
import { computed, ref } from '@vuedraw/core'

interface Todo {
  id: number
  text: string
  done: boolean
}

const draft = ref('')
const nextId = ref(3)
const todos = ref<Todo[]>([
  { id: 1, text: 'Learn VueDraw', done: false },
  { id: 2, text: 'Build a Todo app', done: true },
])
const remaining = computed(() => todos.value.filter((todo) => !todo.done).length)

function addTodo(): void {
  const text = draft.value.trim()
  if (!text) return
  todos.value.push({ id: nextId.value, text, done: false })
  nextId.value += 1
  draft.value = ''
}

function todoKey(todo: Todo): number {
  return todo.id
}

function removeTodo(id: number): void {
  todos.value = todos.value.filter((todo) => todo.id !== id)
}
</script>

<style>
.container {
  width: 100%;
  height: 100%;
  padding: 32px;
  background-color: #f3f4f6;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.title {
  flex-shrink: 0;
  color: #111827;
  font-size: 28px;
  font-weight: 600;
}

.summary {
  flex-shrink: 0;
  color: #6b7280;
  font-size: 16px;
}

.editor {
  width: 500px;
  flex-shrink: 0;
  flex-direction: row;
  gap: 8px;
}

.task-input {
  flex-grow: 1;
  font-size: 16px;
}

.add {
  background-color: #2563eb;
  flex-shrink: 0;
}

.list {
  width: 500px;
  flex-grow: 1;
  flex-direction: column;
}

.empty {
  color: #9ca3af;
  font-size: 16px;
}

.todo-row {
  width: 500px;
  padding: 8px;
  background-color: #ffffff;
  border-radius: 8px;
  flex-direction: row;
  align-items: center;
  gap: 8px;
}

.todo-text {
  flex-grow: 1;
  color: #111827;
  font-size: 16px;
}

.done {
  color: #9ca3af;
}

.delete {
  background-color: #dc2626;
  font-size: 14px;
  flex-shrink: 0;
}
</style>
