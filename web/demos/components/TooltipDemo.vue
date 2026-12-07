<template>
  <Text class="demo-title">Tooltip</Text>
  <View class="btn-row">
    <Tooltip text="分享到所有设备"><Button class="btn">分享</Button></Tooltip>
    <Tooltip text="删除后不可恢复" placement="bottom"><Button class="btn btn-danger">删除</Button></Tooltip>
  </View>
  <Text class="hint">悬停 0.6s 显示 · 上方无空间自动翻转</Text>
</template>
