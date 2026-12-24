import { SelectFiles, ParseFiles, ExportExcel } from "../wailsjs/go/main/App";
import { OnFileDrop } from "../wailsjs/runtime/runtime";

// 全局存储当前解析出的所有发票明细
let parsedItems = [];

const dropZone = document.getElementById("drop-zone");
const tableBody = document.getElementById("table-body");
const statusText = document.getElementById("status-text");
const btnClear = document.getElementById("btn-clear");
const btnExport = document.getElementById("btn-export");

// 1. 监听 Wails 原生文件拖拽事件
OnFileDrop((x, y, paths) => {
  dropZone.classList.remove("drag-active");
  if (paths && paths.length > 0) {
    handleFiles(paths);
  }
}, true); // 第二个参数 true 表示仅在带有 --wails-drop-target: drop 的元素上触发

// 拖拽视觉高亮反馈
dropZone.addEventListener("dragover", () =>
  dropZone.classList.add("drag-active"),
);
dropZone.addEventListener("dragleave", () =>
  dropZone.classList.remove("drag-active"),
);

// 2. 点击拖拽区打开文件选择弹窗
dropZone.addEventListener("click", async () => {
  try {
    const paths = await SelectFiles();
    if (paths && paths.length > 0) {
      await handleFiles(paths);
    }
  } catch (err) {
    alert("选择文件出错: " + err);
  }
});

// 3. 调用 Go 后端解析文件并追加到列表
async function handleFiles(paths) {
  statusText.innerHTML = "正在解析发票，请稍候...";
  try {
    const newItems = await ParseFiles(paths);
    if (newItems && newItems.length > 0) {
      parsedItems = parsedItems.concat(newItems);
      renderTable();
    } else {
      alert("未在所选文件中提取到有效的发票明细。");
      updateStatus();
    }
  } catch (err) {
    alert("解析失败：\n" + err);
    updateStatus();
  }
}

// 4. 渲染预览表格
function renderTable() {
  updateStatus();
  if (parsedItems.length === 0) {
    tableBody.innerHTML =
      '<tr><td colspan="12" class="empty-tip">暂无数据，请先添加发票文件</td></tr>';
    btnClear.disabled = true;
    btnExport.disabled = true;
    return;
  }

  btnClear.disabled = false;
  btnExport.disabled = false;

  tableBody.innerHTML = parsedItems
    .map(
      (item, index) => `
        <tr>
            <td>${index + 1}</td>
            <td>${escapeHtml(item.invoiceNo)}</td>
            <td>${escapeHtml(item.issueDate)}</td>
            <td>${escapeHtml(item.name)}</td>
            <td>${escapeHtml(item.spec)}</td>
            <td>${escapeHtml(item.unit)}</td>
            <td class="num">${escapeHtml(item.quantity)}</td>
            <td class="num">${escapeHtml(item.unitPrice)}</td>
            <td class="num">${escapeHtml(item.amount)}</td>
            <td class="num">${escapeHtml(item.taxRate)}</td>
            <td class="num">${escapeHtml(item.taxAmount)}</td>
            <td>${escapeHtml(item.sellerName)}</td>
        </tr>
    `,
    )
    .join("");
}

function updateStatus() {
  statusText.innerHTML = `当前已提取 <strong>${parsedItems.length}</strong> 条商品明细`;
}

// 5. 清空列表
btnClear.addEventListener("click", () => {
  parsedItems = [];
  renderTable();
});

// 6. 导出 Excel
btnExport.addEventListener("click", async () => {
  clearError();
  try {
    const savedPath = await ExportExcel(parsedItems);
    if (savedPath) {
      alert("导出成功！文件已保存至：\n" + savedPath);
    }
  } catch (err) {
    showError(err);
  }
});

// 防止特殊字符破坏 HTML 结构
function escapeHtml(str) {
  if (!str) return "";
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

const errorBanner = document.getElementById("error-banner");
const errorMsg = document.getElementById("error-msg");

function showError(err) {
  errorMsg.textContent = String(err);
  errorBanner.style.display = "block";
}

function clearError() {
  errorBanner.style.display = "none";
  errorMsg.textContent = "";
}
