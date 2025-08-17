const bookTitleElement = document.getElementById('book-title');
const bookAuthorElement = document.getElementById('book-author');
const bookGenreElement = document.getElementById('book-genre');
const likeBtn = document.getElementById('like-btn');
const dislikeBtn = document.getElementById('dislike-btn');

let currentBookId = null;

// Function to fetch a book from the backend
async function fetchBook() {
    try {
        const response = await fetch('http://localhost:8080/api/books');
        const bookData = await response.json();

        // Check for the error message from the backend
        if (bookData.error) {
            bookTitleElement.textContent = bookData.error;
            bookAuthorElement.textContent = '';
            bookGenreElement.textContent = '';
            // Hide buttons as there's nothing left to rate
            likeBtn.style.display = 'none';
            dislikeBtn.style.display = 'none';
            currentBookId = null;
            return;
        }

        // Store the book's ID for the rating request
        currentBookId = bookData.id;

        // Update the HTML with the book data
        bookTitleElement.textContent = bookData.title;
        bookAuthorElement.textContent = `by ${bookData.author}`;
        bookGenreElement.textContent = `(${bookData.genre})`;

        // Show buttons again in case they were hidden
        likeBtn.style.display = 'inline-block';
        dislikeBtn.style.display = 'inline-block';

    } catch (error) {
        console.error('Error fetching book:', error);
        bookTitleElement.textContent = 'Failed to load books. Please try again later.';
        bookAuthorElement.textContent = '';
        bookGenreElement.textContent = '';
        likeBtn.style.display = 'none';
        dislikeBtn.style.display = 'none';
        currentBookId = null;
    }
}

// Function to send the rating to the backend
async function rateBook(rating) {
    if (currentBookId === null) {
        return;
    }
    
    try {
        await fetch('http://localhost:8080/api/rate', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ book_id: currentBookId, rating_value: rating })
        });
        
        // Fetch the next book after rating
        fetchBook();

    } catch (error) {
        console.error('Error rating book:', error);
    }
}

// Add event listeners to the buttons
likeBtn.addEventListener('click', () => {
    rateBook(1); // 1 for "like"
});

dislikeBtn.addEventListener('click', () => {
    rateBook(-1); // -1 for "dislike"
});

// Fetch the first book when the page loads
fetchBook();