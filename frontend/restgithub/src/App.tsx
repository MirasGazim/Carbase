import { useState } from 'react';
import axios from 'axios';
import './App.css';

type Repository = {
  id: number;
  full_name: string;
  html_url: string;
  description: string | null;
};

function App() {
  const [keyword, setKeyword] = useState('');
  const [repodata, setRepodata] = useState<Repository[]>([]);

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

      {repodata.length === 0 ? (
        <p>No data available</p>
      ) : (
        <table>
          <tbody>
            {repodata.map(repo => (
              <tr key={repo.id}>
                <td>{repo.full_name}</td>
                <td>
                  <a href={repo.html_url} target="_blank" rel="noreferrer">
                    {repo.html_url}
                  </a>
                  {repo.description && <p>{repo.description}</p>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

export default App;