# TF-IDF (Term Frequency-Inverse Document Frequency)

TF-IDF is a weighting scheme from the **vector space model** of information retrieval.[^1]
It gives high weight to terms that:

- appear frequently in a given document (high term frequency, TF), and
- appear in relatively few documents overall (high inverse document frequency, IDF).

A common log-scaled formulation is:

$$
w_{t,d}
  = \bigl(1 + \ln \mathrm{tf}_{t,d}\bigr)
    \cdot \ln \left( \frac{N}{\mathrm{df}_t} \right)
$$

Where:

- $\mathrm{tf}_{t,d}$ is the count of term $t$ in document $d$
- $\mathrm{df}_t$ is the number of documents that contain $t$
- $N$ is the total number of documents in the collection

If we split out TF and IDF explicitly:

$$
\mathrm{tf}(t,d) = 1 + \ln \mathrm{tf}_{t,d}
$$

$$
\mathrm{idf}(t) = \ln \left( \frac{N}{\mathrm{df}_t} \right)
$$

then the TF-IDF weight is just:

$$
w_{t,d} = \mathrm{tf}(t,d) \cdot \mathrm{idf}(t)
$$

A simple document score for a query $q$ is the sum of weights over the query terms:

$$
\mathrm{score}_{\text{TF-IDF}}(d, q)
  = \sum_{t \in q} \mathrm{tf}(t,d) \cdot \mathrm{idf}(t)
$$

[^1]: Christopher D. Manning, Prabhakar Raghavan, and Hinrich Schütze, *Introduction to Information Retrieval*, Cambridge University Press, 2008. <https://nlp.stanford.edu/IR-book/pdf/irbookonlinereading.pdf>
