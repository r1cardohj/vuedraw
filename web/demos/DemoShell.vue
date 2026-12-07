<template>
  <View class="demo-shell">
    <slot />
    <PopperHost />
    <ToastHost />
  </View>
</template>

<style>
.demo-shell {
  width: 100%;
  height: 100%;
  position: relative;
  padding: 16px;
  background-color: #f3f4f6;
  flex-direction: column;
  gap: 10px;
  overflow-y: scroll;
}

.demo-title {
  color: #111827;
  font-size: 15px;
  font-weight: 600;
}

.btn-row {
  flex-direction: row;
  gap: 8px;
  flex-wrap: wrap;
}

.btn {
  padding-top: 6px;
  padding-right: 12px;
  padding-bottom: 6px;
  padding-left: 12px;
  background-color: #2563eb;
  border-radius: 8px;
  color: #ffffff;
  font-size: 13px;
  flex-shrink: 0;
}

.btn-danger {
  background-color: #dc2626;
}

.hint {
  color: #6b7280;
  font-size: 12px;
}
</style>
