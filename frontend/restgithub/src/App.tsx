import { useState } from 'react';
import axios from 'axios';
import './App.css';
import { AgGridReact } from 'ag-grid-react';
import { ModuleRegistry, AllCommunityModule } from 'ag-grid-community';
import type { ColDef, ICellRendererParams } from 'ag-grid-community';
import 'ag-grid-community/styles/ag-grid.css';
import 'ag-grid-community/styles/ag-theme-material.css';
ModuleRegistry.registerModules([AllCommunityModule]);

type Repository = {
  id: number;
  full_name: string;
  html_url: string;
};

function App() {
  const [keyword, setKeyword] = useState('');
  const [repodata, setRepodata] = useState<Repository[]>([]);
  const [columnDefs] = useState<ColDef[]>([
    { field: 'id', sortable: true, filter: true },
    { field: 'full_name', sortable: true, filter: true },
    { field: 'html_url', sortable: true, filter: true },
    {
      headerName: 'Actions',
      field: 'full_name',
      cellRenderer: (params: ICellRendererParams) => (
        <button onClick={() => alert(params.value)}>
          Press me
        </button>
      ),
    },
  ]);

  const handleClick = () => {
    if (!keyword.trim()) {
      return;
    }

    axios.get<{ items: Repository[] }>(`https://api.github.com/search/repositories?q=${encodeURIComponent(keyword)}`)
      .then(response => setRepodata(response.data.items))
      .catch(err => console.error(err));  
  };

  return (
    <>
      <input
        value={keyword}
        onChange={e => setKeyword(e.target.value)}
        placeholder="Введите ключевое слово..."
      />
      <button onClick={handleClick}>Fetch</button>
      <div className="ag-theme-material" style={{ height: 500, width: 950, marginTop: 15 }}>
        <AgGridReact
          rowData={repodata}
          columnDefs={columnDefs}
          theme="legacy"
          pagination={true}
          paginationPageSize={8}
          paginationPageSizeSelector={[8, 16, 30]}
        />
      </div>
    </>
  );
}

export default App;